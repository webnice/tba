// Package middleware — готовые middleware для пакета handlers: логирование
// обновлений, ограничение по чатам и ограничение частоты событий пользователя.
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

// Logging Логирование входящих обновлений.
func Logging(logger PrintfLogger) (ret handlers.MiddlewareFunc) {
	const (
		tplUpdate = "handlers: обновление update_id=%d text=%q."
	)
	ret = func(ctx handlers.Context, next func() error) (err error) {
		var (
			updateID int64
			text     string
		)
		// Данные обновления для журнала.
		if upd := ctx.Update(); upd != nil {
			updateID = upd.UpdateID
		}
		text = ctx.Text()
		if logger != nil {
			logger.Printf(tplUpdate, updateID, text)
		}
		err = next()

		return
	}

	return
}

// ChatAllowlist Пропуск только обновлений из разрешённых чатов.
func ChatAllowlist(allowed ...int64) (ret handlers.MiddlewareFunc) {
	ret = func(ctx handlers.Context, next func() error) (err error) {
		var (
			chatID int64
			has    bool
		)
		// Чат события; обновление без чата пропускается.
		if chat := ctx.Chat(); chat != nil {
			chatID = chat.ID
			has = true
		}
		if !has || slices.Contains(allowed, chatID) {
			err = next()
		}

		return
	}

	return
}

// ChatDenylist Блокировка обновлений из запрещённых чатов.
func ChatDenylist(denied ...int64) (ret handlers.MiddlewareFunc) {
	ret = func(ctx handlers.Context, next func() error) (err error) {
		var (
			chatID int64
			has    bool
		)
		// Чат события; обновление без чата пропускается.
		if chat := ctx.Chat(); chat != nil {
			chatID = chat.ID
			has = true
		}
		if !has || !slices.Contains(denied, chatID) {
			err = next()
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
	ret = func(ctx handlers.Context, next func() error) (err error) {
		var (
			userID int64
			now    time.Time
			prev   time.Time
			ok     bool
		)
		// Пользователь события; событие без пользователя пропускается.
		sender := ctx.Sender()
		if sender == nil {
			err = next()

			return
		}
		userID = sender.ID
		now = time.Now()
		mu.Lock()
		prev, ok = last[userID]
		if !ok || now.Sub(prev) >= interval {
			last[userID] = now
			mu.Unlock()
			err = next()

			return
		}
		mu.Unlock()

		return
	}

	return
}
