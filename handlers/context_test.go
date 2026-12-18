package handlers

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/webnice/tba/v11/bot"
	"github.com/webnice/tba/v11/types"
)

// Ключи контекста для тестов.
type testCtxKey int

const (
	testKeyValue testCtxKey = iota + 1
	testKeyAPI
)

// HTTP-клиент, сохраняющий контекст последнего запроса.
type ctxCaptureClient struct {
	ctx context.Context
}

// Do Выполнение запроса с сохранением его контекста.
func (c *ctxCaptureClient) Do(req *http.Request) (*http.Response, error) {
	const body = `{"ok":true,"result":{"id":1,"is_bot":true,"first_name":"bot"}}`

	c.ctx = req.Context()

	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     make(http.Header),
	}, nil
}

// Пользовательская реализация Context для проверки обёртки valueContext.
type stubContext struct {
	context.Context
}

// Text Текст сообщения события.
func (stubContext) Text() string { return "" }

// ChatID Идентификатор чата события.
func (stubContext) ChatID() int64 { return 0 }

// SenderID Идентификатор пользователя события.
func (stubContext) SenderID() int64 { return 0 }

// TestMiddlewareContextPropagation Передача значений из общего middleware в подписку, обработчик и API.
func TestMiddlewareContextPropagation(t *testing.T) {
	const (
		tplMissing = "Значение ключа %d не дошло до %s."
		tplAPI     = "Контекст API не наследует значение общего middleware."
		tplGetMe   = "GetMe() вернул ошибку: %v."
	)
	var (
		capture *ctxCaptureClient
		api     *bot.API
		hnd     *Handlers
		err     error
	)

	capture = new(ctxCaptureClient)
	if api, err = bot.New("TOKEN", bot.WithHTTPClient(capture)); err != nil {
		t.Fatalf(tplGetMe, err)
	}
	hnd = New(api)
	hnd.Use(func(ctx Context, next NextFunc) error {
		return next(WithValue(ctx, testKeyValue, "from-global"))
	})
	hnd.Message(func(ctx BotContext, message *types.Message) error {
		var (
			val any
			ok  bool
		)

		if val, ok = ctx.Value(testKeyValue).(string); !ok || val != "from-global" {
			t.Errorf(tplMissing, testKeyValue, "middleware подписки")
		}
		if _, err = ctx.API().GetMe(); err != nil {
			t.Errorf(tplGetMe, err)
		}

		return nil
	}, func(ctx Context, next NextFunc) error {
		if ctx.Value(testKeyValue) != "from-global" {
			t.Errorf(tplMissing, testKeyValue, "middleware подписки")
		}

		return next(WithValue(ctx, testKeyAPI, "from-event"))
	})
	hnd.Process(messageUpdate("контекст"))
	if capture.ctx == nil || capture.ctx.Value(testKeyValue) != "from-global" || capture.ctx.Value(testKeyAPI) != "from-event" {
		t.Fatal(tplAPI)
	}
}

// TestWithContextCustom Обёртка пользовательского Context делегирует методы фоновому контексту.
func TestWithContextCustom(t *testing.T) {
	const (
		tplValue    = "Value() вернул %v, ожидалось %q."
		tplNil      = "WithContext(base, nil) вернул неожиданное значение: %v."
		tplNoErr    = "Err() не вернул ошибку после отмены фонового контекста."
		tplNoDone   = "Done() не закрыт после отмены фонового контекста."
		tplDeadline = "Deadline() вернул неожиданный дедлайн."
	)
	var (
		base    stubContext
		stdCtx  context.Context
		cancel  context.CancelFunc
		wrapped Context
		ok      bool
	)

	base = stubContext{Context: t.Context()}
	stdCtx, cancel = context.WithTimeout(context.WithValue(t.Context(), testKeyValue, "пользовательский"), time.Minute)
	defer cancel()
	wrapped = WithContext(base, stdCtx)
	if wrapped.Value(testKeyValue) != "пользовательский" {
		t.Fatalf(tplValue, wrapped.Value(testKeyValue), "пользовательский")
	}
	if _, ok = wrapped.Deadline(); !ok {
		t.Fatal(tplDeadline)
	}
	cancel()
	if wrapped.Err() == nil {
		t.Fatal(tplNoErr)
	}
	select {
	case <-wrapped.Done():
	default:
		t.Fatal(tplNoDone)
	}
	if got := WithContext(base, nil); got.Value(testKeyValue) != nil {
		t.Fatalf(tplNil, got.Value(testKeyValue))
	}
}
