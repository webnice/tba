package bot

import (
	"context"
	"testing"
)

// TestAPICall Низкоуровневый вызов произвольного метода: кодирование
// параметров структуры и разбор результата в типизированное значение.
func TestAPICall(t *testing.T) {
	const tplFatal = "Call() вернул неожиданную ошибку: %v."

	var (
		m      *mockServer
		api    *API
		err    error
		params struct {
			ChatID int64  `json:"chat_id"`
			Text   string `json:"text"`
		}
		ret struct {
			MessageID int64 `json:"message_id"`
		}
	)

	m = newMockServer(`{"ok":true,"result":{"message_id":42}}`)
	defer m.close()
	api = newMockClient(t, m)
	params.ChatID, params.Text = 100, "привет"
	if err = api.Call(t.Context(), "customMethod", params, &ret); err != nil {
		t.Fatalf(tplFatal, err)
	}
	if ret.MessageID != 42 {
		t.Fatalf("Call() вернул message_id %d, ожидался 42.", ret.MessageID)
	}
	if got := m.getRequests()[0].Get("chat_id"); got != "100" {
		t.Fatalf("Call() отправил chat_id %q, ожидался \"100\".", got)
	}
	if got := m.getRequests()[0].Get("text"); got != "привет" {
		t.Fatalf("Call() отправил text %q, ожидался \"привет\".", got)
	}
	if got := m.getMethods()[0]; got != "customMethod" {
		t.Fatalf("Call() вызвал метод %q, ожидался \"customMethod\".", got)
	}
}

// TestAPICallNil Низкоуровневый вызов без параметров и без результата.
func TestAPICallNil(t *testing.T) {
	var (
		m   *mockServer
		api *API
		err error
	)

	m = newMockServer(`{"ok":true,"result":true}`)
	defer m.close()
	api = newMockClient(t, m)
	if err = api.Call(context.Background(), "pingMethod", nil, nil); err != nil {
		t.Fatalf("Call() вернул неожиданную ошибку: %v.", err)
	}
}
