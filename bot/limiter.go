package bot

import (
	"context"
	"sync"
	"time"
)

// Стандартные интервалы лимитера отправки.
const (
	// Стандартный глобальный интервал отправки: 30 сообщений в секунду.
	defaultGlobalInterval = time.Second / 30
	// Стандартный интервал отправки в один чат: 1 сообщение в секунду.
	defaultChatInterval = time.Second
)

// SendLimiter Проактивный лимитер скорости отправки сообщений. Ограничивает
// частоту отправки глобально и в разрезе отдельного чата, защищая от ответа
// 429 при массовых рассылках. Безопасен для конкурентного использования.
type SendLimiter struct {
	mux     sync.Mutex
	global  time.Duration
	perChat time.Duration
	last    time.Time
	chats   map[string]time.Time
}

// NewSendLimiter Создаёт лимитер с заданными минимальными интервалами между
// отправками: глобальным и в разрезе одного чата. Интервал <= 0 отключает
// ограничение в соответствующей размерности.
func NewSendLimiter(global, perChat time.Duration) (ret *SendLimiter) {
	ret = &SendLimiter{
		global:  global,
		perChat: perChat,
		chats:   make(map[string]time.Time),
	}

	return
}

// NewDefaultSendLimiter Создаёт лимитер со стандартными ограничениями Telegram:
// глобально 30 сообщений в секунду, в один чат — 1 сообщение в секунду.
func NewDefaultSendLimiter() (ret *SendLimiter) {
	ret = NewSendLimiter(defaultGlobalInterval, defaultChatInterval)

	return
}

// Wait Ожидание разрешения отправки сообщения в указанный чат. Пустой chatID
// означает отправку без привязки к чату, ожидается только глобальное
// ограничение. Отмена ожидания — через контекст.
func (l *SendLimiter) Wait(ctx context.Context, chatID string) (err error) {
	var (
		wait  time.Duration
		w     time.Duration
		now   time.Time
		chat  time.Time
		ok    bool
		timer *time.Timer
	)

	l.mux.Lock()
	// Ожидание по глобальному ограничению.
	now = time.Now()
	if l.global > 0 && now.Sub(l.last) < l.global {
		wait = l.last.Add(l.global).Sub(now)
	}
	// Ожидание по ограничению чата.
	if chatID != "" && l.perChat > 0 {
		if chat, ok = l.chats[chatID]; ok && now.Sub(chat) < l.perChat {
			if w = chat.Add(l.perChat).Sub(now); w > wait {
				wait = w
			}
		}
	}
	l.mux.Unlock()
	// Ожидание истечения интервала с возможностью отмены.
	if wait > 0 {
		timer = time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			err = ctx.Err()
			return
		case <-timer.C:
		}
	}
	// Фиксация факта отправки.
	l.mux.Lock()
	l.last = time.Now()
	if chatID != "" {
		l.chats[chatID] = l.last
	}
	l.mux.Unlock()

	return
}
