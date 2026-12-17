package bot

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/webnice/tba/v11/types"
)

// TestEncodeScalars Кодирование скалярных параметров запроса.
func TestEncodeScalars(t *testing.T) {
	const (
		tplFatalEncode = "encode() вернул ошибку: %v."
		tplWrongValue  = "параметр %q: ожидалось %q, получено %q."
	)

	var (
		api    *API
		err    error
		values map[string]string
		wanted = map[string]string{
			"chat_id":              "100",
			"text":                 "привет",
			"parse_mode":           "HTML",
			"disable_notification": "true",
			"limit":                "10",
			"timeout":              "30",
			"offset":               "-5",
			"latitude":             "55.7558",
			"until_date":           "1700000000",
		}
		req = struct {
			ChatID              *types.ChatID `json:"chat_id"`
			Text                string        `json:"text"`
			ParseMode           *string       `json:"parse_mode,omitempty"`
			DisableNotification *bool         `json:"disable_notification,omitempty"`
			Limit               int32         `json:"limit"`
			Timeout             int64         `json:"timeout"`
			Offset              int32         `json:"offset"`
			Latitude            float64       `json:"latitude"`
			UntilDate           types.Time    `json:"until_date"`
		}{
			ChatID:              &types.ChatID{ID: 100},
			Text:                "привет",
			ParseMode:           ptrOf("HTML"),
			DisableNotification: ptrOf(true),
			Limit:               10,
			Timeout:             30,
			Offset:              -5,
			Latitude:            55.7558,
			UntilDate:           types.Time{Time: time.Unix(1700000000, 0).UTC()},
		}
	)

	api = &API{}
	if values, err = api.encodeMap(req); err != nil {
		t.Fatalf(tplFatalEncode, err)
	}
	for key, want := range wanted {
		if values[key] != want {
			t.Errorf(tplWrongValue, key, want, values[key])
		}
	}
	if len(values) != len(wanted) {
		t.Errorf("число параметров: ожидалось %d, получено %d: %v.", len(wanted), len(values), values)
	}
}

// TestEncodeChatID Кодирование идентификатора чата: число и @username.
func TestEncodeChatID(t *testing.T) {
	const tplWrongValue = "параметр chat_id: ожидалось %q, получено %q."

	var (
		api    *API
		err    error
		values map[string]string
	)

	api = &API{}
	// Числовой идентификатор.
	if values, err = api.encodeMap(struct {
		ChatID types.ChatID `json:"chat_id"`
	}{ChatID: types.ChatID{ID: -100}}); err != nil {
		t.Fatalf("encode() вернул ошибку: %v.", err)
	}
	if values["chat_id"] != "-100" {
		t.Errorf(tplWrongValue, "-100", values["chat_id"])
	}
	// Имя пользователя.
	if values, err = api.encodeMap(struct {
		ChatID types.ChatID `json:"chat_id"`
	}{ChatID: types.ChatID{Username: "channel"}}); err != nil {
		t.Fatalf("encode() вернул ошибку: %v.", err)
	}
	if values["chat_id"] != "@channel" {
		t.Errorf(tplWrongValue, "@channel", values["chat_id"])
	}
}

// TestEncodeJSON Кодирование вложенных объектов и списков в JSON.
func TestEncodeJSON(t *testing.T) {
	const tplWrongValue = "параметр %q: ожидалось %q, получено %q."

	var (
		api    *API
		err    error
		values map[string]string
		cid    = types.ChatID{ID: 100}
	)

	api = &API{}
	if values, err = api.encodeMap(struct {
		ChatID      types.ChatID          `json:"chat_id"`
		ReplyMarkup types.ReplyMarkup     `json:"reply_markup,omitempty"`
		Entities    []types.MessageEntity `json:"entities,omitempty"`
	}{
		ChatID:      cid,
		ReplyMarkup: &types.InlineKeyboardMarkup{InlineKeyboard: [][]types.InlineKeyboardButton{{{Text: "да", CallbackData: "yes"}}}},
		Entities:    []types.MessageEntity{{Type: "bold", Offset: 0, Length: 4}},
	}); err != nil {
		t.Fatalf("encode() вернул ошибку: %v.", err)
	}
	if values["chat_id"] != "100" {
		t.Errorf(tplWrongValue, "chat_id", "100", values["chat_id"])
	}
	if values["reply_markup"] == "" {
		t.Errorf("параметр reply_markup не закодирован.")
	}
	// Список сущностей кодируется JSON-массивом с сохранением значений полей.
	var entities []types.MessageEntity
	if err = json.Unmarshal([]byte(values["entities"]), &entities); err != nil {
		t.Fatalf("параметр entities содержит некорректный JSON: %v.", err)
	}
	if len(entities) != 1 || entities[0].Type != "bold" || entities[0].Offset != 0 || entities[0].Length != 4 {
		t.Errorf("параметр entities: неожиданное содержимое: %v.", entities)
	}
}

// TestEncodeOmitempty Пропуск незаполненных необязательных параметров.
func TestEncodeOmitempty(t *testing.T) {
	const tplExtraParam = "необязательный параметр %q не должен отправляться."

	var (
		api    *API
		err    error
		values map[string]string
	)

	api = &API{}
	if values, err = api.encodeMap(struct {
		Text                string                `json:"text"`
		ParseMode           *string               `json:"parse_mode,omitempty"`
		Markup              types.ReplyMarkup     `json:"reply_markup,omitempty"`
		Entities            []types.MessageEntity `json:"entities,omitempty"`
		DisableNotification *bool                 `json:"disable_notification,omitempty"`
	}{Text: "x"}); err != nil {
		t.Fatalf("encode() вернул ошибку: %v.", err)
	}
	for _, key := range []string{"parse_mode", "reply_markup", "entities", "disable_notification"} {
		if _, ok := values[key]; ok {
			t.Errorf(tplExtraParam, key)
		}
	}
}

// TestBackoff Задержки повторов сетевых ошибок.
func TestBackoff(t *testing.T) {
	const tplWrongDelay = "backoff(%d): ожидалось %s, получено %s."

	var (
		rc = &retryConfiguration{attempts: 10, base: time.Millisecond * 100}
	)

	if rc.backoff(0) != time.Millisecond*100 {
		t.Errorf(tplWrongDelay, 0, time.Millisecond*100, rc.backoff(0))
	}
	if rc.backoff(1) != time.Millisecond*200 {
		t.Errorf(tplWrongDelay, 1, time.Millisecond*200, rc.backoff(1))
	}
	if rc.backoff(3) != time.Millisecond*800 {
		t.Errorf(tplWrongDelay, 3, time.Millisecond*800, rc.backoff(3))
	}
	if rc.backoff(20) != maximumRetryDelay {
		t.Errorf(tplWrongDelay, 20, maximumRetryDelay, rc.backoff(20))
	}
}

// TestLimiter Ожидание лимитера: глобальное и по чату.
func TestLimiter(t *testing.T) {
	const (
		tplFatalWait = "Wait() вернул ошибку: %v."
		tplTooFast   = "вызов %d выполнен раньше глобального интервала: %s."
	)

	var (
		err      error
		interval = time.Millisecond * 50
		lim      = NewSendLimiter(interval, interval)
		ctx      = t.Context()
		first    time.Time
		second   time.Time
	)

	if err = lim.Wait(ctx, "100"); err != nil {
		t.Fatalf(tplFatalWait, err)
	}
	first = time.Now()
	if err = lim.Wait(ctx, "100"); err != nil {
		t.Fatalf(tplFatalWait, err)
	}
	second = time.Now()
	if second.Sub(first) < interval {
		t.Errorf(tplTooFast, 2, second.Sub(first))
	}
	if err = lim.Wait(ctx, "200"); err != nil {
		t.Fatalf(tplFatalWait, err)
	}
	// Другой чат не ждёт повторного глобального интервала ограничения чата.
}

// Локальный хелпер заполнения указателей для тестов.
func ptrOf[T any](v T) *T { return &v }

// Кодирование в map для удобства сравнения в тестах.
func (api *API) encodeMap(req any) (map[string]string, error) {
	var (
		values url.Values
		err    error
		ret    = make(map[string]string)
		key    string
	)

	if values, err = api.encode(req); err != nil {
		return nil, err
	}
	for key = range values {
		ret[key] = values.Get(key)
	}

	return ret, nil
}

// TestDoRequestBranches Проверяет пустой запрос, ошибку кодирования и отмену лимитером.
func TestDoRequestBranches(t *testing.T) {
	const (
		errNet             = "сбой сети"
		tplFatalDo         = "doRequest(nil) вернул ошибку: %v."
		tplWantEncErr      = "doRequest() с неподдерживаемым полем не вернул ошибку."
		tplFatalNew        = "New() вернул ошибку: %v."
		tplFatalFirst      = "Первый GetMe() вернул ошибку: %v."
		tplWantLimit       = "GetMe() после отмены контекста не вернул ошибку лимитера."
		tplWantRetryCancel = "GetMe() не вернул ошибку отмены во время повтора."
	)

	var (
		m      *mockServer
		api    *API
		ctx    context.Context
		cancel context.CancelFunc
		err    error
	)

	m = newMockServer()
	defer m.close()
	api = newMockClient(t, m)
	// Запрос без параметров и без результата.
	if err = api.doRequest(t.Context(), "testMethod", nil, nil); err != nil {
		t.Fatalf(tplFatalDo, err)
	}
	// Ошибка кодирования неподдерживаемого типа поля.
	if err = api.doRequest(t.Context(), "testMethod", struct {
		Ch chan int `json:"ch"`
	}{Ch: make(chan int)}, nil); err == nil {
		t.Error(tplWantEncErr)
	}
	// Ошибка multipart-кодирования при наличии файла и неподдерживаемого поля.
	if _, err = api.encodePayload(struct {
		Doc types.File `json:"doc"`
		Ch  chan int   `json:"ch"`
	}{Doc: types.FileFromBytes([]byte("x")), Ch: make(chan int)}); err == nil {
		t.Error(tplWantEncErr)
	}
	// Отмена контекста при ожидании лимитера.
	if api, err = New("TOKEN",
		WithEndpoint(m.endpoint(), m.endpoint()),
		WithHTTPClient(failHTTPClient{err: errors.New(errNet)}),
		WithRetry(3, time.Hour),
	); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	ctx, cancel = context.WithCancel(t.Context())
	go func() {
		time.Sleep(time.Millisecond * 20)
		cancel()
	}()
	if _, err = api.WithContext(ctx).GetMe(); err == nil {
		t.Error(tplWantRetryCancel)
	}
	// Ошибка лимитера при отменённом контексте.
	m.close()
	m = newMockServer(`{"ok":true,"result":{"id":1,"is_bot":true,"first_name":"b"}}`)
	defer m.close()
	if api, err = New("TOKEN", WithEndpoint(m.endpoint(), m.endpoint()), WithSendLimiter(NewSendLimiter(time.Hour, 0))); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	if _, err = api.GetMe(); err != nil {
		t.Fatalf(tplFatalFirst, err)
	}
	ctx, cancel = context.WithCancel(t.Context())
	cancel()
	if _, err = api.WithContext(ctx).GetMe(); !errors.Is(err, context.Canceled) {
		t.Error(tplWantLimit)
	}
}

// TestAttemptErrors Проверяет ошибки создания запроса и ожидания лимита частоты.
func TestAttemptErrors(t *testing.T) {
	const (
		answer429   = `{"ok":false,"error_code":429,"description":"Too Many Requests"}`
		tplFatalNew = "New() вернул ошибку: %v."
		tplWantErr  = "Ожидалась ошибка вызова."
		tplCancel   = "Ожидалась context.Canceled, получено %v."
	)

	var (
		m      *mockServer
		api    *API
		ctx    context.Context
		cancel context.CancelFunc
		err    error
	)

	// Некорректный URL эндпоинта.
	if api, err = New("TOKEN", WithEndpoint("://bad", "://bad")); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	if err = api.doRequest(t.Context(), "getMe", nil, nil); err == nil {
		t.Error(tplWantErr)
	}
	// 429 без retry_after: ожидание по умолчанию прерывается отменой контекста.
	m = newMockServer(answer429)
	defer m.close()
	api = newMockClient(t, m)
	ctx, cancel = context.WithCancel(t.Context())
	go func() {
		time.Sleep(time.Millisecond * 20)
		cancel()
	}()
	if err = api.WithContext(ctx).doRequest(ctx, "getMe", nil, nil); !errors.Is(err, context.Canceled) {
		t.Errorf(tplCancel, err)
	}
}

// TestDecodeEnvelopeErrors Проверяет ветки разбора конверта ответа.
func TestDecodeEnvelopeErrors(t *testing.T) {
	const (
		tplWantErr  = "decodeEnvelope(%s) не вернул ошибку."
		tplFatalDec = "decodeEnvelope(%s) вернул ошибку: %v."
	)

	var (
		api  *API
		resp *http.Response
		num  int64
		msg  types.Message
		err  error
	)

	api = &API{}
	// Некорректный JSON конверта.
	resp = &http.Response{Body: io.NopCloser(strings.NewReader("{bad"))}
	if err = api.decodeEnvelope(resp, nil); err == nil {
		t.Errorf(tplWantErr, "bad json")
	}
	// Ошибка API без parameters.
	resp = &http.Response{Body: io.NopCloser(strings.NewReader(`{"ok":false,"error_code":400,"description":"bad"}`))}
	if err = api.decodeEnvelope(resp, nil); err == nil {
		t.Errorf(tplWantErr, "no parameters")
	}
	// Пустой result при непустом ret.
	resp = &http.Response{Body: io.NopCloser(strings.NewReader(`{"ok":true}`))}
	if err = api.decodeEnvelope(resp, &num); err != nil {
		t.Errorf(tplFatalDec, "empty result", err)
	}
	// Результат true для метода Message or True в не-bool цель.
	resp = &http.Response{Body: io.NopCloser(strings.NewReader(`{"ok":true,"result":true}`))}
	if err = api.decodeEnvelope(resp, &msg); err != nil {
		t.Errorf(tplFatalDec, "true into Message", err)
	}
	// Несовместимый тип результата.
	resp = &http.Response{Body: io.NopCloser(strings.NewReader(`{"ok":true,"result":"abc"}`))}
	if err = api.decodeEnvelope(resp, &num); err == nil {
		t.Errorf(tplWantErr, "type mismatch")
	}
}

// TestFloodRetryAfter Проверяет приоритет заголовка Retry-After над параметром тела.
func TestFloodRetryAfter(t *testing.T) {
	const (
		tplWrong = "floodRetryAfter(%q): ожидалось %s, получено %s."
	)

	var (
		cases []struct {
			header string
			param  int64
			want   time.Duration
		}
		resp *http.Response
		got  time.Duration
	)

	cases = []struct {
		header string
		param  int64
		want   time.Duration
	}{
		{header: "3", param: 9, want: time.Second * 3},
		{header: "bad", param: 2, want: time.Second * 2},
		{header: "", param: 0, want: 0},
	}
	for _, tc := range cases {
		resp = &http.Response{Header: http.Header{"Retry-After": []string{tc.header}}}
		got = floodRetryAfter(resp, &Error{Parameters: types.ResponseParameters{RetryAfter: tc.param}})
		if got != tc.want {
			t.Errorf(tplWrong, tc.header, tc.want, got)
		}
	}
}

// TestEncodeAllKinds Проверяет все поддерживаемые типы параметров и служебные теги.
func TestEncodeAllKinds(t *testing.T) {
	const (
		tplFatalEnc = "encode() вернул ошибку: %v."
		tplWrongVal = "Параметр %q: ожидалось %q, получено %q."
		tplWantErr  = "encode() с каналом не вернул ошибку."
		tplOmit     = "Параметр %q должен быть пропущен."
	)

	var (
		api    *API
		values map[string]string
		err    error
	)

	api = &API{}
	type sample struct {
		I     int        `json:"i"`
		I8    int8       `json:"i8"`
		I16   int16      `json:"i16"`
		I32   int32      `json:"i32"`
		I64   int64      `json:"i64"`
		F32   float32    `json:"f32"`
		Uint  uint       `json:"uint"`
		Time  time.Time  `json:"time"`
		Skip  string     `json:"-"`
		Empty string     `json:""`
		File  types.File `json:"file"`
		Omit  types.File `json:"omit,omitempty"`
		NilP  *string    `json:"nil_p,omitempty"`
		ReqP  *string    `json:"req_p"`
	}
	if values, err = api.encodeMap(&sample{
		I:     5,
		I8:    -8,
		I16:   -16,
		I32:   -32,
		I64:   -64,
		F32:   1.5,
		Uint:  7,
		Time:  time.Unix(1700000000, 0).UTC(),
		Skip:  "skip",
		Empty: "empty",
		File:  types.FileID("fid"),
		Omit:  types.FileFromBytes(nil),
	}); err != nil {
		t.Fatalf(tplFatalEnc, err)
	}
	for key, want := range map[string]string{
		"i": "5", "i8": "-8", "i16": "-16", "i32": "-32", "i64": "-64", "f32": "1.5", "uint": "7", "time": "1700000000", "file": "fid", "req_p": "",
	} {
		if values[key] != want {
			t.Errorf(tplWrongVal, key, want, values[key])
		}
	}
	for _, key := range []string{"Skip", "Empty", "omit", "nil_p"} {
		if _, ok := values[key]; ok {
			t.Errorf(tplOmit, key)
		}
	}
	// Канал не кодируется.
	if _, err = api.encode(struct {
		Ch chan int `json:"ch"`
	}{Ch: make(chan int)}); err == nil {
		t.Error(tplWantErr)
	}
}
