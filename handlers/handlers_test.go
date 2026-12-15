package handlers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/webnice/tba/v11/bot"
	"github.com/webnice/tba/v11/types"
)

// newTestHandlers Создание диспетчера с тестовым клиентом.
func newTestHandlers(t *testing.T, opt ...Option) (ret *Handlers) {
	var (
		api *bot.API
		err error
	)

	if api, err = bot.New("TOKEN"); err != nil {
		t.Fatalf("bot.New() вернул ошибку: %v.", err)
	}
	ret = New(api, opt...)

	return
}

// testTime Тестовое время события.
func testTime() (ret types.Time) {
	ret = types.Time{Time: time.Unix(1700000000, 0).UTC()}

	return
}

// messageUpdate Обновление с текстовым сообщением.
func messageUpdate(text string) (ret *types.Update) {
	ret = &types.Update{UpdateID: 1, Message: types.Message{
		MessageID: 1,
		Date:      testTime(),
		Text:      text,
		Chat:      types.Chat{ID: 100, Type: "private"},
		From:      types.User{ID: 7, FirstName: "tester"},
	}}

	return
}

// TestDispatchMessage Диспетчеризация события message.
func TestDispatchMessage(t *testing.T) {
	const tplFatal = "обработчик сообщения не вызван."

	var (
		hnd   *Handlers
		calls int
		text  string
	)

	hnd = newTestHandlers(t)
	hnd.Message(func(ctx Context, message *types.Message) error {
		calls++
		text = message.Text

		return nil
	})
	hnd.Process(messageUpdate("привет"))
	if calls != 1 || text != "привет" {
		t.Fatalf("обработчик: вызовов %d, текст %q.", calls, text)
	}
}

// TestDispatchSubtypePriority Подтип контента имеет приоритет над базовым событием.
func TestDispatchSubtypePriority(t *testing.T) {
	var (
		hnd        *Handlers
		messageCnt int
		textCnt    int
	)

	hnd = newTestHandlers(t)
	hnd.Message(func(ctx Context, message *types.Message) error {
		messageCnt++

		return nil
	})
	hnd.MessageText(func(ctx Context, message *types.Message) error {
		textCnt++

		return nil
	})
	// Текстовое сообщение: срабатывает только подтип.
	hnd.Process(messageUpdate("hello"))
	// Сообщение с фото без текста: срабатывает только базовое событие.
	hnd.Process(&types.Update{UpdateID: 2, Message: types.Message{
		MessageID: 2, Date: testTime(),
		Photo: []types.PhotoSize{{FileID: "f", Width: 1, Height: 1}},
		Chat:  types.Chat{ID: 100, Type: "private"},
	}})
	if messageCnt != 1 || textCnt != 1 {
		t.Fatalf("ожидалось message=1, text=1; получено message=%d, text=%d.", messageCnt, textCnt)
	}
}

// TestMiddlewareChain Порядок общих и per-event middleware.
func TestMiddlewareChain(t *testing.T) {
	var (
		hnd   *Handlers
		order []string
	)

	hnd = newTestHandlers(t)
	hnd.Use(func(ctx Context, next func() error) error {
		order = append(order, "global")

		return next()
	})
	hnd.Message(func(ctx Context, message *types.Message) error {
		order = append(order, "handler")

		return nil
	}, func(ctx Context, next func() error) error {
		order = append(order, "event")

		return next()
	})
	hnd.Process(messageUpdate("x"))
	if len(order) != 3 || order[0] != "global" || order[1] != "event" || order[2] != "handler" {
		t.Fatalf("порядок цепочки: %v.", order)
	}
}

// TestErrorHandler Ошибка обработчика передаётся ErrorHandler.
func TestErrorHandler(t *testing.T) {
	const expected = "сбой обработки"

	var (
		hnd     *Handlers
		got     error
		payload int64
	)

	hnd = newTestHandlers(t, WithErrorHandler(func(ctx Context, err error) {
		got, payload = err, ctx.Update().UpdateID
	}))
	hnd.Message(func(ctx Context, message *types.Message) error {
		return errors.New(expected)
	})
	hnd.Process(messageUpdate("x"))
	if got == nil || got.Error() != expected || payload != 1 {
		t.Fatalf("ErrorHandler: err=%v, update_id=%d.", got, payload)
	}
}

// TestPanicRecovery Паника обработчика не роняет диспетчер.
func TestPanicRecovery(t *testing.T) {
	var (
		hnd *Handlers
		got error
	)

	hnd = newTestHandlers(t, WithErrorHandler(func(ctx Context, err error) {
		got = err
	}))
	hnd.Message(func(ctx Context, message *types.Message) error {
		panic("бум")
	})
	hnd.Process(messageUpdate("x"))
	if got == nil {
		t.Fatalf("паника не передана в ErrorHandler.")
	}
}

// TestDefaultHandler Необработанное обновление попадает в Default.
func TestDefaultHandler(t *testing.T) {
	var (
		hnd *Handlers
		got *types.Update
	)

	hnd = newTestHandlers(t)
	hnd.Default(func(ctx Context, update *types.Update) error {
		got = update

		return nil
	})
	hnd.Process(&types.Update{UpdateID: 9, Poll: types.Poll{ID: "p", Question: "вопрос"}})
	if got == nil || got.UpdateID != 9 {
		t.Fatalf("Default: %+v.", got)
	}
}

// TestTelegramUser Сквозное событие пользователя для обновления с User.
func TestTelegramUser(t *testing.T) {
	var (
		hnd    *Handlers
		userID int64
	)

	hnd = newTestHandlers(t)
	hnd.TelegramUser(func(ctx Context, user *types.User) error {
		userID = user.ID

		return nil
	})
	hnd.Process(messageUpdate("x"))
	if userID != 7 {
		t.Fatalf("TelegramUser: ожидался user_id 7, получено %d.", userID)
	}
}

// TestWebhookHandlerHTTP Приём webhook диспетчером: обработка и ответ 204.
func TestWebhookHandlerHTTP(t *testing.T) {
	const body = `{"update_id":11,"message":{"message_id":4,"date":1700000000,"chat":{"id":100,"type":"private"},"text":"привет"}}`

	var (
		hnd      *Handlers
		recorder *httptest.ResponseRecorder
		request  *http.Request
		err      error
		calls    int
	)

	hnd = newTestHandlers(t)
	hnd.MessageText(func(ctx Context, message *types.Message) error {
		calls++

		return nil
	})
	recorder = httptest.NewRecorder()
	if request, err = http.NewRequestWithContext(t.Context(), http.MethodPost, "/hook", strings.NewReader(body)); err != nil {
		t.Fatalf("NewRequestWithContext() вернул ошибку: %v.", err)
	}
	hnd.WebhookHandler().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("код ответа: ожидался 204, получен %d.", recorder.Code)
	}
	if calls != 1 {
		t.Fatalf("обработчик не вызван: вызовов %d.", calls)
	}
}

// TestContextShortcuts Шорткаты контекста события.
func TestContextShortcuts(t *testing.T) {
	var (
		hnd    *Handlers
		text   string
		chat   int64
		sender int64
	)

	hnd = newTestHandlers(t)
	hnd.Message(func(ctx Context, message *types.Message) error {
		text, chat, sender = ctx.Text(), ctx.Chat().ID, ctx.Sender().ID

		return nil
	})
	hnd.Process(messageUpdate("короткий путь"))
	if text != "короткий путь" || chat != 100 || sender != 7 {
		t.Fatalf("шорткаты: text=%q chat=%d sender=%d.", text, chat, sender)
	}
}
