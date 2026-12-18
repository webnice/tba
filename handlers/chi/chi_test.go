package chi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/webnice/tba/v11/bot"
	"github.com/webnice/tba/v11/handlers"
	"github.com/webnice/tba/v11/types"
)

// Роутер chi с контроллером webhook, как в проектах wd.
func newTestRouter(hnd *handlers.Handlers, token string) (ret *chi.Mux) {
	var (
		ctrl *Controller
	)

	ctrl = New(hnd, token)
	ret = chi.NewRouter()
	ret.Route("/telegram", func(r chi.Router) {
		r.Post("/webhook/{token}", ctrl.Webhook)
	})

	return
}

// Маркер пути: sha256(токен) в hex.
func hash(token string) (ret string) {
	var (
		sum [sha256.Size]byte
	)

	sum = sha256.Sum256([]byte(token))
	ret = hex.EncodeToString(sum[:])

	return
}

// TestWebhookController Приём webhook chi-контроллером: диспетчеризация и 204.
func TestWebhookController(t *testing.T) {
	const (
		token = "bot-token-123"
		body  = `{"update_id":21,"message":{"message_id":5,"date":1700000000,"chat":{"id":100,"type":"private"},"text":"привет"}}`
	)

	var (
		api    *bot.API
		hnd    *handlers.Handlers
		router *chi.Mux
		rec    *httptest.ResponseRecorder
		req    *http.Request
		err    error
		calls  int
	)

	if api, err = bot.New("TOKEN"); err != nil {
		t.Fatalf("bot.New() вернул ошибку: %v.", err)
	}
	hnd = handlers.New(api)
	hnd.MessageText(func(ctx handlers.BotContext, message *types.Message) error {
		calls++

		return nil
	})
	router = newTestRouter(hnd, token)
	rec = httptest.NewRecorder()
	if req, err = http.NewRequestWithContext(t.Context(), http.MethodPost, "/telegram/webhook/"+hash(token), strings.NewReader(body)); err != nil {
		t.Fatalf("NewRequestWithContext() вернул ошибку: %v.", err)
	}
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("код ответа: ожидался 204, получен %d.", rec.Code)
	}
	if calls != 1 {
		t.Fatalf("обработчик не вызван: вызовов %d.", calls)
	}
}

// TestWebhookControllerToken Несовпадение маркера пути: 405.
func TestWebhookControllerToken(t *testing.T) {
	const body = `{"update_id":22}`

	var (
		api    *bot.API
		hnd    *handlers.Handlers
		router *chi.Mux
		rec    *httptest.ResponseRecorder
		req    *http.Request
		err    error
	)

	if api, err = bot.New("TOKEN"); err != nil {
		t.Fatalf("bot.New() вернул ошибку: %v.", err)
	}
	hnd = handlers.New(api)
	router = newTestRouter(hnd, "bot-token-123")
	rec = httptest.NewRecorder()
	if req, err = http.NewRequestWithContext(t.Context(), http.MethodPost, "/telegram/webhook/"+hash("другой-токен"), strings.NewReader(body)); err != nil {
		t.Fatalf("NewRequestWithContext() вернул ошибку: %v.", err)
	}
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("код ответа: ожидался 405, получен %d.", rec.Code)
	}
}

// TestWebhookControllerBadJSON Некорректное тело запроса при верном маркере: код 400.
func TestWebhookControllerBadJSON(t *testing.T) {
	const (
		token       = "bot-token-123"
		tplFatalNew = "bot.New() вернул ошибку: %v."
		tplFatalReq = "NewRequestWithContext() вернул ошибку: %v."
		tplWrong    = "Код ответа: ожидался 400, получен %d."
	)

	var (
		api    *bot.API
		hnd    *handlers.Handlers
		router *chi.Mux
		rec    *httptest.ResponseRecorder
		req    *http.Request
		err    error
	)

	if api, err = bot.New("TOKEN"); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	hnd = handlers.New(api)
	router = newTestRouter(hnd, token)
	rec = httptest.NewRecorder()
	if req, err = http.NewRequestWithContext(t.Context(), http.MethodPost, "/telegram/webhook/"+hash(token), strings.NewReader("{bad")); err != nil {
		t.Fatalf(tplFatalReq, err)
	}
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf(tplWrong, rec.Code)
	}
}

// TestWebhookControllerProcessorFunc Приём webhook пользовательским ProcessorFunc (например, асинхронная шина).
func TestWebhookControllerProcessorFunc(t *testing.T) {
	const (
		token        = "bot-token-123"
		body         = `{"update_id":33}`
		tplReq       = "NewRequestWithContext() вернул ошибку: %v."
		tplCalls     = "ProcessorFunc: ожидался 1 вызов, получено %d."
		tplUpdate    = "Получено обновление %d, ожидалось update_id=33."
		tplWrongCode = "Код ответа: ожидался %d, получен %d."
	)
	var (
		ctrl   *Controller
		router *chi.Mux
		rec    *httptest.ResponseRecorder
		req    *http.Request
		calls  int
		err    error
	)

	ctrl = New(ProcessorFunc(func(ctx context.Context, update *types.Update) {
		calls++
		if update.UpdateID != 33 {
			t.Errorf(tplUpdate, update.UpdateID)
		}
	}), token)
	router = chi.NewRouter()
	router.Post("/telegram/webhook/{token}", ctrl.Webhook)
	rec = httptest.NewRecorder()
	if req, err = http.NewRequestWithContext(t.Context(), http.MethodPost, "/telegram/webhook/"+hash(token), strings.NewReader(body)); err != nil {
		t.Fatalf(tplReq, err)
	}
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf(tplWrongCode, http.StatusNoContent, rec.Code)
	}
	if calls != 1 {
		t.Fatalf(tplCalls, calls)
	}
}
