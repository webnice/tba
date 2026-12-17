package middleware

import (
	"context"
	"testing"
	"time"

	"github.com/webnice/tba/v11/bot"
	"github.com/webnice/tba/v11/handlers"
	"github.com/webnice/tba/v11/types"
)

// Фейковый контекст события для тестов middleware.
type fakeContext struct {
	// Встроенный контекст.
	context.Context
	// update Обновление Telegram.
	update *types.Update
	// chat Чат события.
	chat *types.Chat
	// sender Пользователь события.
	sender *types.User
	// text Текст сообщения события.
	text string
}

// Update Обновление Telegram.
func (f *fakeContext) Update() *types.Update { return f.update }

// API Handle клиента Bot API с контекстом обновления.
func (f *fakeContext) API() *bot.API { return nil }

// Text Текст сообщения события.
func (f *fakeContext) Text() string { return f.text }

// Chat Чат события; nil, если событие не привязано к чату.
func (f *fakeContext) Chat() *types.Chat { return f.chat }

// Sender Пользователь — инициатор события.
func (f *fakeContext) Sender() *types.User { return f.sender }

// ChatID Идентификатор чата события; 0, если событие не привязано к чату.
func (f *fakeContext) ChatID() (ret int64) {
	if f.chat != nil {
		ret = f.chat.ID
	}

	return
}

// SenderID Идентификатор пользователя — инициатора события.
func (f *fakeContext) SenderID() (ret int64) {
	if f.sender != nil {
		ret = f.sender.ID
	}

	return
}

// TestChatAllowlist Разрешённый чат проходит, запрещённый блокируется, обновление без чата проходит.
func TestChatAllowlist(t *testing.T) {
	const (
		tplCalls = "middleware: ожидалось вызовов next: %d, получено: %d."
		tplErr   = "middleware: неожиданная ошибка: %v."
	)
	var (
		mw    handlers.MiddlewareFunc
		ctx   *fakeContext
		calls int
		err   error
		next  func() error
	)
	mw = ChatAllowlist(100)
	next = func() (err error) {
		calls++

		return
	}
	// Разрешённый чат.
	ctx = &fakeContext{Context: context.Background(), chat: &types.Chat{ID: 100}}
	calls = 0
	if err = mw(ctx, next); err != nil {
		t.Fatalf(tplErr, err)
	}
	if calls != 1 {
		t.Fatalf(tplCalls, 1, calls)
	}
	// Запрещённый чат.
	ctx.chat = &types.Chat{ID: 200}
	calls = 0
	if err = mw(ctx, next); err != nil {
		t.Fatalf(tplErr, err)
	}
	if calls != 0 {
		t.Fatalf(tplCalls, 0, calls)
	}
	// Обновление без чата.
	ctx.chat = nil
	calls = 0
	if err = mw(ctx, next); err != nil {
		t.Fatalf(tplErr, err)
	}
	if calls != 1 {
		t.Fatalf(tplCalls, 1, calls)
	}
}

// TestUserLimiter Второй вызов подряд одного пользователя блокируется.
func TestUserLimiter(t *testing.T) {
	const (
		tplCalls = "middleware: ожидалось вызовов next: %d, получено: %d."
		tplErr   = "middleware: неожиданная ошибка: %v."
	)
	var (
		mw    handlers.MiddlewareFunc
		ctx   *fakeContext
		calls int
		err   error
		next  func() error
	)
	mw = UserLimiter(time.Minute)
	next = func() (err error) {
		calls++

		return
	}
	ctx = &fakeContext{Context: context.Background(), sender: &types.User{ID: 42}}
	// Первый вызов проходит.
	if err = mw(ctx, next); err != nil {
		t.Fatalf(tplErr, err)
	}
	if calls != 1 {
		t.Fatalf(tplCalls, 1, calls)
	}
	// Второй вызов подряд блокируется.
	if err = mw(ctx, next); err != nil {
		t.Fatalf(tplErr, err)
	}
	if calls != 1 {
		t.Fatalf(tplCalls, 1, calls)
	}
}
