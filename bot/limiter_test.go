package bot

import (
	"context"
	"errors"
	"testing"
	"time"
)

// TestNewDefaultSendLimiter Проверяет стандартные интервалы лимитера.
func TestNewDefaultSendLimiter(t *testing.T) {
	const tplWrong = "Интервал лимитера: ожидалось global=%s perChat=%s, получено global=%s perChat=%s."

	var lim *SendLimiter

	lim = NewDefaultSendLimiter()
	if lim.global != defaultGlobalInterval || lim.perChat != defaultChatInterval {
		t.Errorf(tplWrong, defaultGlobalInterval, defaultChatInterval, lim.global, lim.perChat)
	}
}

// TestLimiterPerChatWait Проверяет преобладание интервала чата над глобальным и пустой chatID.
func TestLimiterPerChatWait(t *testing.T) {
	const (
		tplFatalWait = "Wait() вернул ошибку: %v."
		tplTooFast   = "Повторная отправка в чат выполнена раньше интервала: %s."
	)

	var (
		ctx  = t.Context()
		lim  = NewSendLimiter(time.Millisecond, time.Millisecond*40)
		err  error
		prev time.Time
	)

	if err = lim.Wait(ctx, ""); err != nil {
		t.Fatalf(tplFatalWait, err)
	}
	if err = lim.Wait(ctx, "100"); err != nil {
		t.Fatalf(tplFatalWait, err)
	}
	prev = time.Now()
	if err = lim.Wait(ctx, "100"); err != nil {
		t.Fatalf(tplFatalWait, err)
	}
	if time.Since(prev) < time.Millisecond*35 {
		t.Errorf(tplTooFast, time.Since(prev))
	}
}

// TestLimiterCancel Проверяет отмену ожидания лимитера через контекст.
func TestLimiterCancel(t *testing.T) {
	const (
		tplFatalFirst = "Первый Wait() вернул ошибку: %v."
		tplWantCancel = "Wait() после отмены контекста: ожидалась context.Canceled, получено %v."
	)

	var (
		ctx    context.Context
		cancel context.CancelFunc
		lim    = NewSendLimiter(time.Second, time.Second)
		err    error
	)

	if err = lim.Wait(t.Context(), "100"); err != nil {
		t.Fatalf(tplFatalFirst, err)
	}
	ctx, cancel = context.WithCancel(t.Context())
	cancel()
	if err = lim.Wait(ctx, "100"); !errors.Is(err, context.Canceled) {
		t.Errorf(tplWantCancel, err)
	}
}
