package handlers

import (
	"testing"

	"github.com/gotd/td/tg"

	"github.com/webnice/tba/v11/client"
)

// textContainer Контейнер обновлений с текстовым сообщением.
func textContainer(text string, userID, chatID int64) (ret *tg.Updates) {
	ret = &tg.Updates{
		Updates: []tg.UpdateClass{&tg.UpdateNewMessage{Message: &tg.Message{
			ID:      1,
			PeerID:  &tg.PeerUser{UserID: chatID},
			FromID:  &tg.PeerUser{UserID: userID},
			Message: text,
			Date:    1,
		}}},
		Users: []tg.UserClass{&tg.User{ID: userID, FirstName: "tester"}},
	}

	return
}

// photoContainer Контейнер обновлений с фотографией.
func photoContainer(userID int64) (ret *tg.Updates) {
	ret = &tg.Updates{
		Updates: []tg.UpdateClass{&tg.UpdateNewMessage{Message: &tg.Message{
			ID:     1,
			PeerID: &tg.PeerUser{UserID: userID},
			FromID: &tg.PeerUser{UserID: userID},
			Media:  &tg.MessageMediaPhoto{},
			Date:   1,
		}}},
		Users: []tg.UserClass{&tg.User{ID: userID}},
	}

	return
}

// newClientDispatcher Диспетчер клиента без сети.
func newClientDispatcher() (ret *Client) {
	var (
		cli *client.API
		err error
	)

	if cli, err = client.New(1, "hash"); err != nil {
		panic(err)
	}
	ret = NewClient(cli)

	return
}

// TestClientMessageText Диспетчеризация текстового сообщения клиента.
func TestClientMessageText(t *testing.T) {
	const tplFatal = "обработчик текстового сообщения не вызван."

	var (
		hnd     *Client
		called  bool
		gotText string
		gotID   int64
		gotUser int64
	)

	hnd = newClientDispatcher()
	hnd.MessageText(func(ctx ClientContext, message *tg.Message) error {
		called, gotText = true, ctx.Text()
		gotID = ctx.ChatID()
		if sender := ctx.Sender(); sender != nil {
			gotUser = sender.ID
		}

		return nil
	})
	hnd.Handle(t.Context(), textContainer("привет", 7, 7))
	if !called {
		t.Fatal(tplFatal)
	}
	if gotText != "привет" {
		t.Fatalf("Текст: ожидалось %q, получено %q.", "привет", gotText)
	}
	if gotID != 7 {
		t.Fatalf("ChatID: ожидалось 7, получено %d.", gotID)
	}
	if gotUser != 7 {
		t.Fatalf("Sender: ожидался пользователь 7, получено %d.", gotUser)
	}
}

// TestClientMessagePhoto Подтип медиа фотографии имеет приоритет.
func TestClientMessagePhoto(t *testing.T) {
	var (
		hnd       *Client
		photo     bool
		base      bool
		rawCalled bool
	)

	hnd = newClientDispatcher()
	hnd.MessagePhoto(func(ctx ClientContext, message *tg.Message) error {
		photo = true

		return nil
	})
	hnd.Message(func(ctx ClientContext, message *tg.Message) error {
		base = true

		return nil
	})
	hnd.RawUpdate(func(ctx ClientContext, update tg.UpdateClass) error {
		rawCalled = true

		return nil
	})
	hnd.Handle(t.Context(), photoContainer(9))
	if !photo {
		t.Fatal("Обработчик фотографии не вызван.")
	}
	if base {
		t.Fatal("Базовый обработчик вызван вместо подтипа.")
	}
	if rawCalled {
		t.Fatal("RawUpdate вызван для обработанного события.")
	}
}

// TestClientDefault Необработанное обновление передаётся обработчику Default.
func TestClientDefault(t *testing.T) {
	var (
		hnd    *Client
		called bool
		raw    tg.UpdateClass
	)

	hnd = newClientDispatcher()
	hnd.Default(func(ctx ClientContext, update tg.UpdateClass) error {
		called, raw = true, update

		return nil
	})
	hnd.Handle(t.Context(), &tg.Updates{Updates: []tg.UpdateClass{&tg.UpdateMessagePoll{}}})
	if !called {
		t.Fatal("Обработчик Default не вызван.")
	}
	if _, ok := raw.(*tg.UpdateMessagePoll); !ok {
		t.Fatalf("Неверный тип необработанного обновления: %T.", raw)
	}
}

// TestClientShortMessage Короткое обновление личного сообщения.
func TestClientShortMessage(t *testing.T) {
	var (
		hnd      *Client
		called   bool
		gotShort string
	)

	hnd = newClientDispatcher()
	hnd.MessageText(func(ctx ClientContext, message *tg.Message) error {
		called, gotShort = true, ctx.Text()

		return nil
	})
	hnd.Handle(t.Context(), &tg.UpdateShortMessage{ID: 1, UserID: 5, Message: "коротко", Date: 1})
	if !called {
		t.Fatal("Обработчик короткого сообщения не вызван.")
	}
	if gotShort != "коротко" {
		t.Fatalf("Текст: ожидалось %q, получено %q.", "коротко", gotShort)
	}
}

// TestClientMiddleware Общий middleware применяется к событиям клиента.
func TestClientMiddleware(t *testing.T) {
	var (
		hnd    *Client
		called bool
		order  []string
	)

	hnd = newClientDispatcher()
	hnd.Use(func(ctx Context, next func() error) error {
		order = append(order, "middleware")

		return next()
	})
	hnd.MessageText(func(ctx ClientContext, message *tg.Message) error {
		called = true
		order = append(order, "handler")

		return nil
	})
	hnd.Handle(t.Context(), textContainer("x", 1, 1))
	if !called {
		t.Fatal("Обработчик не вызван.")
	}
	if len(order) != 2 || order[0] != "middleware" || order[1] != "handler" {
		t.Fatalf("Неверный порядок цепочки: %v.", order)
	}
}
