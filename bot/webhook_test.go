package bot

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/webnice/tba/v11/types"
)

// TestWebhookHandler Приём обновления webhook: разбор тела и передача в fn.
func TestWebhookHandler(t *testing.T) {
	const body = `{"update_id":10,"message":{"message_id":3,"date":1700000000,"chat":{"id":100,"type":"private"},"text":"привет"}}`

	var (
		m        *mockServer
		api      *API
		recorder *httptest.ResponseRecorder
		got      *types.Update
		gotCtx   context.Context
		request  *http.Request
		err      error
	)

	m = newMockServer()
	defer m.close()
	api = newMockClient(t, m)
	handler := api.WebhookHandler(func(ctx context.Context, update *types.Update) {
		got, gotCtx = update, ctx
	})
	recorder = httptest.NewRecorder()
	if request, err = http.NewRequestWithContext(t.Context(), http.MethodPost, "/hook", strings.NewReader(body)); err != nil {
		t.Fatalf("NewRequestWithContext() вернул ошибку: %v.", err)
	}
	handler(recorder, request)
	// Ответ 204 и переданное обновление.
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("код ответа: ожидался 204, получен %d.", recorder.Code)
	}
	if got == nil || got.UpdateID != 10 || got.Message.Text != "привет" {
		t.Fatalf("обновление передано некорректно: %+v.", got)
	}
	if gotCtx == nil {
		t.Fatalf("контекст запроса не передан в fn.")
	}
}

// TestWebhookHandlerBadRequest Некорректное тело запроса: код 400.
func TestWebhookHandlerBadRequest(t *testing.T) {
	var (
		m        *mockServer
		api      *API
		recorder *httptest.ResponseRecorder
		request  *http.Request
		err      error
	)

	m = newMockServer()
	defer m.close()
	api = newMockClient(t, m)
	handler := api.WebhookHandler(func(ctx context.Context, update *types.Update) {})
	recorder = httptest.NewRecorder()
	if request, err = http.NewRequestWithContext(t.Context(), http.MethodPost, "/hook", strings.NewReader("{bad json")); err != nil {
		t.Fatalf("NewRequestWithContext() вернул ошибку: %v.", err)
	}
	handler(recorder, request)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("код ответа: ожидался 400, получен %d.", recorder.Code)
	}
}

// TestWebhookHandlerMethod Метод, отличный от POST: код 405.
func TestWebhookHandlerMethod(t *testing.T) {
	var (
		m        *mockServer
		api      *API
		recorder *httptest.ResponseRecorder
		request  *http.Request
		err      error
	)

	m = newMockServer()
	defer m.close()
	api = newMockClient(t, m)
	handler := api.WebhookHandler(func(ctx context.Context, update *types.Update) {})
	recorder = httptest.NewRecorder()
	if request, err = http.NewRequestWithContext(t.Context(), http.MethodGet, "/hook", nil); err != nil {
		t.Fatalf("NewRequestWithContext() вернул ошибку: %v.", err)
	}
	handler(recorder, request)
	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("код ответа: ожидался 405, получен %d.", recorder.Code)
	}
}
