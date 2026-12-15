package bot

import (
	"context"
	"encoding/json"
	"net/url"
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
		ctx      = context.Background()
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

// ptrOf Локальный хелпер заполнения указателей для тестов.
func ptrOf[T any](v T) *T { return &v }

// encodeMap Кодирование в map для удобства сравнения в тестах.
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
