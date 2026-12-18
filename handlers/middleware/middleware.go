package middleware

import (
	"slices"
	"sync"
	"time"

	"github.com/webnice/tba/v11/handlers"
)

// PrintfLogger Интерфейс логгера middleware.
type PrintfLogger interface {
	// Printf Печать сообщения по формату.
	Printf(format string, args ...any)
}

// Logging Логирование входящих событий.
func Logging(logger PrintfLogger) (ret handlers.MiddlewareFunc) {
	const (
		tplEvent = "handlers: событие chat_id=%d sender_id=%d text=%q."
	)
	ret = func(ctx handlers.Context, next handlers.NextFunc) (err error) {
		// Данные события для журнала.
		if logger != nil {
			logger.Printf(tplEvent, ctx.ChatID(), ctx.SenderID(), ctx.Text())
		}
		err = next(ctx)

		return
	}

	return
}

// ChatAllowlist Пропуск только событий из разрешённых чатов.
func ChatAllowlist(allowed ...int64) (ret handlers.MiddlewareFunc) {
	ret = func(ctx handlers.Context, next handlers.NextFunc) (err error) {
		var (
			chatID = ctx.ChatID()
		)
		// Событие без чата пропускается.
		if chatID == 0 || slices.Contains(allowed, chatID) {
			err = next(ctx)
		}

		return
	}

	return
}

// ChatDenylist Блокировка событий из запрещённых чатов.
func ChatDenylist(denied ...int64) (ret handlers.MiddlewareFunc) {
	ret = func(ctx handlers.Context, next handlers.NextFunc) (err error) {
		var (
			chatID = ctx.ChatID()
		)
		// Событие без чата пропускается.
		if chatID == 0 || !slices.Contains(denied, chatID) {
			err = next(ctx)
		}

		return
	}

	return
}

// UserLimiter Минимальный интервал между событиями одного пользователя.
func UserLimiter(interval time.Duration) (ret handlers.MiddlewareFunc) {
	var (
		mu   sync.Mutex
		last map[int64]time.Time
	)
	last = make(map[int64]time.Time)
	ret = func(ctx handlers.Context, next handlers.NextFunc) (err error) {
		var (
			userID = ctx.SenderID()
			now    time.Time
			prev   time.Time
			ok     bool
		)
		// Событие без пользователя пропускается.
		if userID == 0 {
			err = next(ctx)

			return
		}
		now = time.Now()
		mu.Lock()
		prev, ok = last[userID]
		if !ok || now.Sub(prev) >= interval {
			last[userID] = now
			mu.Unlock()
			err = next(ctx)

			return
		}
		mu.Unlock()

		return
	}

	return
}
