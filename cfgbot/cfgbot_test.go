package cfgbot

import (
	"context"
	"strings"
	"testing"

	"github.com/webnice/tba/v11/handlers"
	"github.com/webnice/tba/v11/testutil"
)

// Тестовый контекст события для прямого вызова middleware.
type testEventContext struct {
	context.Context
}

func (testEventContext) Text() string    { return "" }
func (testEventContext) ChatID() int64   { return 0 }
func (testEventContext) SenderID() int64 { return 0 }

// TestNewDefaults Значения объекта по умолчанию до запуска.
func TestNewDefaults(t *testing.T) {
	const (
		tplReady = "IsReady() до запуска должен возвращать false."
		tplAPI   = "API() до запуска должен возвращать nil."
		tplHnd   = "Handlers() до запуска должен возвращать nil."
		tplErr   = "Errors() вернул другой справочник ошибок."
	)
	var b = New()

	if b.IsReady() {
		t.Fatal(tplReady)
	}
	if b.API() != nil {
		t.Fatal(tplAPI)
	}
	if b.Handlers() != nil {
		t.Fatal(tplHnd)
	}
	if b.Errors() != Errors() {
		t.Fatal(tplErr)
	}
}

// TestStartNilConfig Запуск с nil-конфигурацией возвращает ошибку ConfigNil.
func TestStartNilConfig(t *testing.T) {
	const tplNoErr = "Start(ctx, nil) не вернул ошибку ConfigNil."
	var (
		b   = New()
		err = b.Start(t.Context(), nil)
	)

	if !Errors().ConfigNil.Is(err) {
		t.Fatal(tplNoErr)
	}
}

// TestStartWithSetupAndRecovery Вызов WithSetup до приёма обновлений и перехват паники.
func TestStartWithSetupAndRecovery(t *testing.T) {
	const (
		fixtureMe     = `{"id":1,"is_bot":true,"first_name":"Бот","username":"testbot"}`
		expectedPanic = "тестовая паника"
		tplStart      = "Start() вернул ошибку: %v."
		tplSetup      = "WithSetup: ожидался 1 вызов с не-nil диспетчером, получено %d."
		tplNotReady   = "IsReady() после Start() должен возвращать true."
		tplBotUser    = "BotUser().Username: ожидался %q, получен %q."
		tplNoPanic    = "RecoveryMiddleware не перехватил панику."
		tplWrongErr   = "Ошибка паники %q не содержит ожидаемый фрагмент %q."
	)
	var (
		mock       *testutil.MockHTTPClient
		b          Interface
		ctx        handlers.Context
		setupCalls int
		err        error
	)

	mock = testutil.NewMockHTTPClient().QueueJSON(fixtureMe)
	b = New(
		WithHTTPClient(mock),
		WithSetup(func(hnd *handlers.Handlers) {
			if hnd != nil {
				setupCalls++
			}
		}),
	)
	if err = b.Start(t.Context(), &Configuration{Token: "TOKEN", Webhook: "-"}); err != nil {
		t.Fatalf(tplStart, err)
	}
	if setupCalls != 1 {
		t.Fatalf(tplSetup, setupCalls)
	}
	if !b.IsReady() {
		t.Fatal(tplNotReady)
	}
	if b.BotUser().Username != "testbot" {
		t.Fatalf(tplBotUser, "testbot", b.BotUser().Username)
	}
	ctx = testEventContext{Context: t.Context()}
	err = b.RecoveryMiddleware()(ctx, func(_ handlers.Context) error {
		panic(expectedPanic)
	})
	if err == nil {
		t.Fatal(tplNoPanic)
	}
	for _, fragment := range []string{expectedPanic, "goroutine"} {
		if !strings.Contains(err.Error(), fragment) {
			t.Fatalf(tplWrongErr, err.Error(), fragment)
		}
	}
}
