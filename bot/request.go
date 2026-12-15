package bot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/webnice/dic"
	"github.com/webnice/tba/v11/types"
)

// Шаблоны сообщений и заголовков запросов.
const (
	tplLogRetryNetwork        = "сетевая ошибка вызова %s, повтор через %s: %v."
	tplLogRetryFlood          = "превышен лимит частоты вызова %s, повтор через %s."
	contentTypeForm           = "application/x-www-form-urlencoded"
	errEncodeUnsupportedField = "не удалось закодировать параметр %q типа %s: %v."
	floodWaitDefault          = time.Second
)

// Конверт ответа Bot API.
type apiResponseEnvelope struct {
	Ok          bool                      `json:"ok"`
	Result      json.RawMessage           `json:"result,omitempty"`
	ErrorCode   int64                     `json:"error_code,omitempty"`
	Description string                    `json:"description,omitempty"`
	Parameters  *types.ResponseParameters `json:"parameters,omitempty"`
}

// requestValidator Интерфейс валидации запроса перед отправкой.
type requestValidator interface {
	Validate() (err error)
}

// requestPayload Тело запроса и служебные данные для HTTP-вызова.
type requestPayload struct {
	// body Тело запроса.
	body io.Reader
	// contentType Тип содержимого тела.
	contentType string
	// chatID Идентификатор чата из параметров для лимитера отправки.
	chatID string
}

// doRequest Выполнение вызова метода API: валидация, кодирование параметров,
// лимитер отправки, повторы сетевых ошибок и ожидание лимита частоты.
// Результат успешного вызова декодируется в ret; ret nil — вызов без результата.
func (api *API) doRequest(ctx context.Context, method string, req any, ret any) (err error) {
	var (
		payload requestPayload
		verr    error
		end     bool
	)

	if ctx == nil {
		ctx = context.Background()
	}
	// Валидация и кодирование параметров запроса.
	if req != nil {
		if v, ok := req.(requestValidator); ok {
			if verr = v.Validate(); verr != nil {
				err = catalog.InvalidRequest.Bind(method, verr.Error())
				return
			}
		}
		if payload, err = api.encodePayload(req); err != nil {
			return
		}
	}
	// Проактивное ограничение скорости отправки.
	if api.limiter != nil {
		if err = api.limiter.Wait(ctx, payload.chatID); err != nil {
			return
		}
	}
	// Цикл попыток вызова с обработкой сетевых сбоев и лимита частоты.
	for n := 0; !end; n++ {
		end, err = api.attempt(ctx, method, payload, ret, n)
	}

	return
}

// encodePayload Кодирование запроса: multipart/form-data при наличии файлов
// с содержимым, иначе application/x-www-form-urlencoded.
func (api *API) encodePayload(req any) (ret requestPayload, err error) {
	var (
		values url.Values
		body   *bytes.Buffer
	)

	if hasUpload(reflect.ValueOf(req)) {
		if body, ret.contentType, err = api.encodeMultipart(req); err != nil {
			return
		}
		ret.body = body
		return
	}
	if values, err = api.encode(req); err != nil {
		return
	}
	ret.body = strings.NewReader(values.Encode())
	ret.contentType = contentTypeForm
	ret.chatID = values.Get(paramChatID)

	return
}

// attempt Одна попытка вызова метода API. Возвращает флаг завершения цикла
// попыток и ошибку попытки; при повторе флаг завершения снят.
func (api *API) attempt(ctx context.Context, method string, payload requestPayload, ret any, n int) (end bool, err error) {
	var (
		request *http.Request
		resp    *http.Response
		apiErr  *Error
		wait    time.Duration
		verr    error
	)

	if request, err = http.NewRequestWithContext(ctx, http.MethodPost, api.methodURL(method), payload.body); err != nil {
		end = true
		return
	}
	request.Header.Set("Content-Type", payload.contentType)
	// Выполнение HTTP-вызова.
	if resp, err = api.client.Do(request); err != nil {
		// Сетевая ошибка: повтор с экспоненциальной задержкой, если включён.
		if api.retry != nil && n < api.retry.attempts {
			wait = api.retry.backoff(n)
			api.logf(tplLogRetryNetwork, method, wait, err)
			if verr = sleepContext(ctx, wait); verr != nil {
				err, end = verr, true
				return
			}
			return
		}
		end = true
		return
	}
	defer drainAndClose(resp.Body)
	// Разбор конверта ответа.
	if err = api.decodeEnvelope(resp, ret); err == nil {
		end = true
		return
	}
	// Обработка ошибки Bot API: ожидание лимита частоты и повтор.
	if errors.As(err, &apiErr) && api.floodRetry && apiErr.Code == statusTooManyRequests {
		if wait = floodRetryAfter(resp, apiErr); wait <= 0 {
			wait = floodWaitDefault
		}
		api.logf(tplLogRetryFlood, method, wait)
		if verr = sleepContext(ctx, wait); verr != nil {
			err, end = verr, true
			return
		}
		return
	}
	end = true

	return
}

// methodURL Адрес вызова метода API по шаблону эндпоинта.
func (api *API) methodURL(method string) (ret string) {
	ret = fmt.Sprintf(api.endpointApi, api.token, method)

	return
}

// fileURL Адрес загрузки файла по шаблону файлового эндпоинта.
func (api *API) fileURL(path string) (ret string) {
	ret = fmt.Sprintf(api.endpointFile, api.token, path)

	return
}

// decodeEnvelope Десериализация конверта ответа и результата вызова.
func (api *API) decodeEnvelope(resp *http.Response, ret any) (err error) {
	var (
		env apiResponseEnvelope
	)

	if err = json.NewDecoder(resp.Body).Decode(&env); err != nil {
		return
	}
	if !env.Ok {
		apiErr := &Error{Code: env.ErrorCode, Description: env.Description}
		if env.Parameters != nil {
			apiErr.Parameters = *env.Parameters
		}
		err = apiErr
		return
	}
	// Методы с результатом «Message or True» возвращают true без объекта.
	if ret == nil || len(env.Result) == 0 || bytes.Equal(bytes.TrimSpace(env.Result), []byte("true")) {
		return
	}
	err = json.Unmarshal(env.Result, ret)

	return
}

// floodRetryAfter Вычисление времени ожидания повтора при превышении лимита
// частоты: заголовок Retry-After, при его отсутствии — параметр retry_after.
func floodRetryAfter(resp *http.Response, apiErr *Error) (ret time.Duration) {
	var (
		raw string
		sec int64
		err error
	)

	if raw = resp.Header.Get(dic.Header().RetryAfter.String()); raw != "" {
		if sec, err = strconv.ParseInt(raw, 10, 64); err == nil {
			ret = time.Duration(sec) * time.Second
		}
	}
	if ret <= 0 {
		ret = time.Duration(apiErr.Parameters.RetryAfter) * time.Second
	}

	return
}

// backoff Вычисление задержки повтора сетевой ошибки: base, 2×base, 4×base…
func (rc *retryConfiguration) backoff(n int) (ret time.Duration) {
	var (
		delay time.Duration
	)

	delay = rc.base << n
	if delay > maximumRetryDelay || delay < rc.base {
		delay = maximumRetryDelay
	}
	ret = delay

	return
}

// sleepContext Ожидание с возможностью отмены через контекст.
func sleepContext(ctx context.Context, d time.Duration) (err error) {
	var (
		timer *time.Timer
	)

	timer = time.NewTimer(d)
	select {
	case <-ctx.Done():
		timer.Stop()
		err = ctx.Err()
	case <-timer.C:
	}

	return
}

// drainAndClose Освобождение тела ответа для повторного использования соединения.
func drainAndClose(body io.ReadCloser) {
	_, _ = io.Copy(io.Discard, io.LimitReader(body, 4096))
	_ = body.Close()
}

// encode Кодирование request-структуры в параметры вызова: скаляры — строки,
// объекты и списки — сериализованный JSON, даты — unixtime.
//
//goland:noinspection GoErrorStringFormat,DuplicatedCode
func (api *API) encode(req any) (ret url.Values, err error) {
	var (
		rv    reflect.Value
		rt    reflect.Type
		field reflect.StructField
		fv    reflect.Value
		tag   string
		name  string
		value string
		n     int
	)

	ret = url.Values{}
	rv, rt = reflect.ValueOf(req), reflect.TypeOf(req)
	if rv.Kind() == reflect.Pointer {
		rv, rt = rv.Elem(), rt.Elem()
	}
	for n = 0; n < rt.NumField(); n++ {
		field = rt.Field(n)
		tag = field.Tag.Get("json")
		if tag == "-" {
			continue
		}
		name = strings.Split(tag, ",")[0]
		if name == "" {
			continue
		}
		fv = rv.Field(n)
		if strings.Contains(tag, ",omitempty") && fv.IsZero() {
			continue
		}
		if value, err = encodeValue(fv); err != nil {
			err = fmt.Errorf(errEncodeUnsupportedField, name, fv.Type(), err)
			return
		}
		if value == "" && strings.Contains(tag, ",omitempty") {
			continue
		}
		ret.Set(name, value)
	}

	return
}

// encodeValue Кодирование одного значения параметра в строку.
func encodeValue(rv reflect.Value) (ret string, err error) {
	var (
		data []byte
	)

	// Разыменование указателей и извлечение динамического типа интерфейсов.
	for rv.Kind() == reflect.Pointer || rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			return
		}
		rv = rv.Elem()
	}
	switch v := rv.Interface().(type) {
	case string:
		ret = v
	case bool:
		ret = strconv.FormatBool(v)
	case int:
		ret = strconv.Itoa(v)
	case int8:
		ret = strconv.FormatInt(int64(v), 10)
	case int16:
		ret = strconv.FormatInt(int64(v), 10)
	case int32:
		ret = strconv.FormatInt(int64(v), 10)
	case int64:
		ret = strconv.FormatInt(v, 10)
	case float32:
		ret = strconv.FormatFloat(float64(v), 'f', -1, 32)
	case float64:
		ret = strconv.FormatFloat(v, 'f', -1, 64)
	case time.Time:
		ret = strconv.FormatInt(v.Unix(), 10)
	case types.Time:
		ret = strconv.FormatInt(v.Unix(), 10)
	case types.ChatID:
		if v.Username != "" {
			ret = "@" + v.Username
			return
		}
		ret = strconv.FormatInt(v.ID, 10)
	case types.File:
		ret = v.Value()
	default:
		// Остальные типы — объекты, списки, карты — сериализуются в JSON.
		if data, err = json.Marshal(rv.Interface()); err != nil {
			return
		}
		ret = string(data)
	}

	return
}
