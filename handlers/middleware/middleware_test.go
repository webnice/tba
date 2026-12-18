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
		next  handlers.NextFunc
	)
	mw = ChatAllowlist(100)
	next = func(_ handlers.Context) (err error) {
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
		next  handlers.NextFunc
	)
	mw = UserLimiter(time.Minute)
	next = func(_ handlers.Context) (err error) {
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

// Тестовый логгер middleware.
type testPrintfLogger struct {
	calls int
}

// Printf Реализация интерфейса PrintfLogger.
func (l *testPrintfLogger) Printf(format string, args ...any) {
	l.calls++
}

// TestLogging Проверяет логирование события и работу с nil-логгером.
func TestLogging(t *testing.T) {
	const (
		tplFatal  = "Logging() вернул ошибку: %v."
		tplNoLog  = "Ожидался вызов logger.Printf."
		tplNoNext = "Обработчик next не вызван."
	)

	var (
		logger *testPrintfLogger
		ctx    *fakeContext
		calls  int
		err    error
		next   handlers.NextFunc
	)

	next = func(_ handlers.Context) (err error) {
		calls++

		return
	}
	ctx = &fakeContext{Context: t.Context(), chat: &types.Chat{ID: 100}, sender: &types.User{ID: 42}, text: "привет"}
	logger = &testPrintfLogger{}
	if err = Logging(logger)(ctx, next); err != nil {
		t.Fatalf(tplFatal, err)
	}
	if logger.calls != 1 {
		t.Error(tplNoLog)
	}
	if calls != 1 {
		t.Error(tplNoNext)
	}
	// Nil-логгер не вызывает панику и пропускает событие.
	if err = Logging(nil)(ctx, next); err != nil {
		t.Fatalf(tplFatal, err)
	}
	if calls != 2 {
		t.Error(tplNoNext)
	}
}

// TestChatDenylist Проверяет блокировку запрещённых чатов и пропуск остальных.
func TestChatDenylist(t *testing.T) {
	const (
		tplFatal = "ChatDenylist() вернул ошибку: %v."
		tplCalls = "Ожидалось вызовов next: %d, получено: %d."
	)

	var (
		mw    handlers.MiddlewareFunc
		ctx   *fakeContext
		calls int
		err   error
		next  handlers.NextFunc
	)

	mw = ChatDenylist(200, 300)
	next = func(_ handlers.Context) (err error) {
		calls++

		return
	}
	// Разрешённый чат.
	ctx = &fakeContext{Context: t.Context(), chat: &types.Chat{ID: 100}}
	if err = mw(ctx, next); err != nil {
		t.Fatalf(tplFatal, err)
	}
	if calls != 1 {
		t.Errorf(tplCalls, 1, calls)
	}
	// Запрещённый чат.
	ctx.chat = &types.Chat{ID: 200}
	if err = mw(ctx, next); err != nil {
		t.Fatalf(tplFatal, err)
	}
	if calls != 1 {
		t.Errorf(tplCalls, 1, calls)
	}
	// Событие без чата пропускается.
	ctx.chat = nil
	if err = mw(ctx, next); err != nil {
		t.Fatalf(tplFatal, err)
	}
	if calls != 2 {
		t.Errorf(tplCalls, 2, calls)
	}
}

// TestUserLimiterNoSender Проверяет пропуск события без пользователя.
func TestUserLimiterNoSender(t *testing.T) {
	const (
		tplFatal = "UserLimiter() вернул ошибку: %v."
		tplCalls = "Ожидалось вызовов next: 1, получено: %d."
	)

	var (
		mw    handlers.MiddlewareFunc
		calls int
		err   error
	)

	mw = UserLimiter(time.Minute)
	ctx := &fakeContext{Context: t.Context()}
	if err = mw(ctx, func(_ handlers.Context) error { calls++; return nil }); err != nil {
		t.Fatalf(tplFatal, err)
	}
	if calls != 1 {
		t.Errorf(tplCalls, calls)
	}
}
