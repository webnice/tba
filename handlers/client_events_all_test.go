package handlers

import (
	"errors"
	"testing"

	"github.com/gotd/td/tg"

	"github.com/webnice/tba/v11/client"
)

// TestSplitUpdatesAllContainers Проверяет разбор всех видов контейнеров обновлений gotd.
func TestSplitUpdatesAllContainers(t *testing.T) {
	const (
		tplWrongLen   = "%T: ожидалось элементов %d, получено %d."
		tplWrongUsers = "%T: ожидалось пользователей %d, получено %d."
	)

	var (
		msg   = &tg.Message{ID: 1, PeerID: &tg.PeerUser{UserID: 10}, FromID: &tg.PeerUser{UserID: 10}, Message: "x"}
		cases []struct {
			in        tg.UpdatesClass
			wantItems int
			wantUsers int
		}
	)

	cases = []struct {
		in        tg.UpdatesClass
		wantItems int
		wantUsers int
	}{
		{&tg.Updates{Updates: []tg.UpdateClass{&tg.UpdateNewMessage{Message: msg}}, Users: []tg.UserClass{&tg.User{ID: 10}, &tg.UserEmpty{ID: 11}}}, 1, 1},
		{&tg.UpdatesCombined{Updates: []tg.UpdateClass{&tg.UpdateNewMessage{Message: msg}}, Users: []tg.UserClass{&tg.User{ID: 10}}}, 1, 1},
		{&tg.UpdateShort{Update: &tg.UpdateNewMessage{Message: msg}}, 1, 0},
		{&tg.UpdateShortMessage{ID: 1, UserID: 10, Message: "x"}, 1, 1},
		{&tg.UpdateShortChatMessage{ID: 1, FromID: 10, ChatID: 20, Message: "x"}, 1, 1},
		{&tg.UpdateShortSentMessage{ID: 1}, 0, 0},
		{nil, 0, 0},
	}
	for _, tc := range cases {
		items, users := splitUpdates(tc.in)
		if len(items) != tc.wantItems {
			t.Errorf(tplWrongLen, tc.in, tc.wantItems, len(items))
		}
		if len(users) != tc.wantUsers {
			t.Errorf(tplWrongUsers, tc.in, tc.wantUsers, len(users))
		}
	}
}

// TestMessageOfAndEventOf Проверяет извлечение сообщения и тип события для всех update-типов.
func TestMessageOfAndEventOf(t *testing.T) {
	const (
		tplWantMsg = "%T: ожидалось сообщение."
		tplNoMsg   = "%T: сообщение не ожидалось."
		tplEvent   = "%T: неверное событие %q."
	)

	var (
		msg = &tg.Message{ID: 1, PeerID: &tg.PeerChat{ChatID: 5}, Message: "x"}
	)

	for _, upd := range []tg.UpdateClass{
		&tg.UpdateNewMessage{Message: msg},
		&tg.UpdateEditMessage{Message: msg},
		&tg.UpdateNewChannelMessage{Message: msg},
		&tg.UpdateNewScheduledMessage{Message: msg},
		&tg.UpdateEditChannelMessage{Message: msg},
	} {
		got, ok := messageOf(upd)
		if !ok || got != msg {
			t.Errorf(tplWantMsg, upd)
		}
	}
	for _, upd := range []tg.UpdateClass{
		&tg.UpdateNewMessage{Message: &tg.MessageService{ID: 1}},
		&tg.UpdateBotCallbackQuery{},
		&tg.UpdateMessagePoll{},
	} {
		if got, ok := messageOf(upd); ok || got != nil {
			t.Errorf(tplNoMsg, upd)
		}
	}
	for _, tc := range []struct {
		upd  tg.UpdateClass
		want Event
	}{
		{&tg.UpdateEditMessage{}, EventEditedMessage},
		{&tg.UpdateEditChannelMessage{}, EventEditedMessage},
		{&tg.UpdateNewScheduledMessage{}, EventMessage},
		{&tg.UpdateNewMessage{}, EventMessage},
	} {
		if got := eventOfUpdate(tc.upd); got != tc.want {
			t.Errorf(tplEvent, tc.upd, got)
		}
	}
}

// TestClientTypedEvents Проверяет все типизированные события и методы ClientContext.
func TestClientTypedEvents(t *testing.T) {
	const (
		tplNotFired = "Событие %T не вызвало обработчик."
		tplPanic    = "Паника обработчика не передана в ErrorHandler."
	)

	var (
		cli *client.API
		hnd *Client
		err error
	)

	if cli, err = client.New(1, "hash"); err != nil {
		t.Fatalf("client.New() вернул ошибку: %v.", err)
	}
	hnd = NewClient(cli)
	for _, tc := range []struct {
		upd tg.UpdateClass
		reg func(*Client, func(ClientContext) error)
	}{
		{&tg.UpdateBotInlineQuery{UserID: 7}, func(c *Client, fn func(ClientContext) error) {
			c.InlineQuery(func(ctx ClientContext, u *tg.UpdateBotInlineQuery) error { return fn(ctx) })
		}},
		{&tg.UpdateBotInlineSend{UserID: 7}, func(c *Client, fn func(ClientContext) error) {
			c.ChosenInlineResult(func(ctx ClientContext, u *tg.UpdateBotInlineSend) error { return fn(ctx) })
		}},
		{&tg.UpdateBotCallbackQuery{UserID: 7}, func(c *Client, fn func(ClientContext) error) {
			c.CallbackQuery(func(ctx ClientContext, u *tg.UpdateBotCallbackQuery) error { return fn(ctx) })
		}},
		{&tg.UpdateMessagePoll{}, func(c *Client, fn func(ClientContext) error) {
			c.register(EventPoll, func(ctx Context, payload any) error { return fn(ctx.(ClientContext)) }, nil)
		}},
		{&tg.UpdateMessagePollVote{Peer: &tg.PeerUser{UserID: 7}}, func(c *Client, fn func(ClientContext) error) {
			c.PollAnswer(func(ctx ClientContext, u *tg.UpdateMessagePollVote) error { return fn(ctx) })
		}},
		{&tg.UpdateBotShippingQuery{UserID: 7}, func(c *Client, fn func(ClientContext) error) {
			c.register(EventShippingQuery, func(ctx Context, payload any) error { return fn(ctx.(ClientContext)) }, nil)
		}},
		{&tg.UpdateBotPrecheckoutQuery{UserID: 7}, func(c *Client, fn func(ClientContext) error) {
			c.register(EventPreCheckoutQuery, func(ctx Context, payload any) error { return fn(ctx.(ClientContext)) }, nil)
		}},
	} {
		called := false
		tc.reg(hnd, func(ctx ClientContext) error {
			called = true
			if ctx.Raw() == nil || ctx.API() == nil {
				t.Error("ClientContext.Raw() или API() вернули nil.")
			}
			if ctx.Message() != nil {
				t.Error("Для типизированного события Message() должен быть nil.")
			}
			return nil
		})
		hnd.TelegramUser(func(ctx ClientContext, u *tg.User) error {
			if ctx.SenderID() != 7 {
				t.Errorf("SenderID: ожидалось 7, получено %d.", ctx.SenderID())
			}
			return nil
		})
		_ = hnd.Handle(t.Context(), &tg.Updates{
			Updates: []tg.UpdateClass{tc.upd},
			Users:   []tg.UserClass{&tg.User{ID: 7, FirstName: "u"}},
		})
		if !called {
			t.Errorf(tplNotFired, tc.upd)
		}
	}
	// PollVote от чата (не пользователя): Sender() == nil.
	hnd.Handle(t.Context(), &tg.UpdateShort{Update: &tg.UpdateMessagePollVote{Peer: &tg.PeerChat{ChatID: 5}}})
	// Паника в обработчике клиента перехватывается.
	var panicErr error
	hPanic := NewClient(cli, WithErrorHandler(func(ctx Context, err error) { panicErr = err }))
	hPanic.MessageText(func(ctx ClientContext, m *tg.Message) error { panic("client boom") })
	_ = hPanic.Handle(t.Context(), textContainer("x", 7, 7))
	if panicErr == nil {
		t.Error(tplPanic)
	}
	// Редактированное сообщение и неизвестный peer.
	hnd.EditedMessage(func(ctx ClientContext, m *tg.Message) error { return nil })
	_ = hnd.Handle(t.Context(), &tg.UpdateShort{Update: &tg.UpdateEditMessage{Message: &tg.Message{
		ID: 1, PeerID: &tg.PeerChannel{ChannelID: 99}, Message: "edited",
	}}})
}

// TestClientMediaSubtypes Проверяет все подтипы медиа сообщений клиента и documentEvent.
func TestClientMediaSubtypes(t *testing.T) {
	const tplNotFired = "Медиа %T (%T) не вызвало обработчик."

	var (
		cli *client.API
		err error
	)

	if cli, err = client.New(1, "hash"); err != nil {
		t.Fatalf("client.New() вернул ошибку: %v.", err)
	}
	for _, tc := range []struct {
		media tg.MessageMediaClass
		reg   func(*Client, func(ClientContext, *tg.Message) error)
	}{
		{&tg.MessageMediaDocument{Document: &tg.Document{Attributes: []tg.DocumentAttributeClass{&tg.DocumentAttributeAudio{Voice: true}}}}, func(c *Client, fn func(ClientContext, *tg.Message) error) { c.MessageVoice(fn) }},
		{&tg.MessageMediaDocument{Document: &tg.Document{Attributes: []tg.DocumentAttributeClass{&tg.DocumentAttributeAudio{Voice: false}}}}, func(c *Client, fn func(ClientContext, *tg.Message) error) { c.MessageAudio(fn) }},
		{&tg.MessageMediaDocument{Document: &tg.Document{Attributes: []tg.DocumentAttributeClass{&tg.DocumentAttributeVideo{}}}}, func(c *Client, fn func(ClientContext, *tg.Message) error) { c.MessageVideo(fn) }},
		{&tg.MessageMediaDocument{Document: &tg.Document{Attributes: []tg.DocumentAttributeClass{&tg.DocumentAttributeSticker{}}}}, func(c *Client, fn func(ClientContext, *tg.Message) error) { c.MessageSticker(fn) }},
		{&tg.MessageMediaDocument{Document: &tg.Document{}}, func(c *Client, fn func(ClientContext, *tg.Message) error) { c.MessageDocument(fn) }},
		{&tg.MessageMediaDocument{Document: &tg.DocumentEmpty{}}, func(c *Client, fn func(ClientContext, *tg.Message) error) { c.MessageDocument(fn) }},
		{&tg.MessageMediaGeo{}, func(c *Client, fn func(ClientContext, *tg.Message) error) { c.MessageLocation(fn) }},
		{&tg.MessageMediaGeoLive{}, func(c *Client, fn func(ClientContext, *tg.Message) error) { c.MessageLocation(fn) }},
		{&tg.MessageMediaVenue{}, func(c *Client, fn func(ClientContext, *tg.Message) error) { c.MessageVenue(fn) }},
		{&tg.MessageMediaContact{}, func(c *Client, fn func(ClientContext, *tg.Message) error) { c.MessageContact(fn) }},
		{&tg.MessageMediaPoll{}, func(c *Client, fn func(ClientContext, *tg.Message) error) { c.MessagePoll(fn) }},
		{&tg.MessageMediaDice{}, func(c *Client, fn func(ClientContext, *tg.Message) error) { c.MessageDice(fn) }},
		{&tg.MessageMediaGame{}, func(c *Client, fn func(ClientContext, *tg.Message) error) { c.MessageGame(fn) }},
		{&tg.MessageMediaInvoice{}, func(c *Client, fn func(ClientContext, *tg.Message) error) { c.MessageInvoice(fn) }},
	} {
		hnd := NewClient(cli)
		called := false
		tc.reg(hnd, func(ctx ClientContext, m *tg.Message) error {
			called = true
			return nil
		})
		_ = hnd.Handle(t.Context(), &tg.UpdateShort{Update: &tg.UpdateNewMessage{Message: &tg.Message{
			ID: 1, PeerID: &tg.PeerUser{UserID: 1}, Media: tc.media,
		}}})
		if !called {
			t.Errorf(tplNotFired, tc.media, tc.media)
		}
	}
	// Неизвестный тип медиа с текстом вызывает MessageText, без текста — Message.
	hnd := NewClient(cli)
	var textCalled, msgCalled bool
	hnd.MessageText(func(ctx ClientContext, m *tg.Message) error { textCalled = true; return nil })
	hnd.Message(func(ctx ClientContext, m *tg.Message) error { msgCalled = true; return nil })
	_ = hnd.Handle(t.Context(), &tg.UpdateShort{Update: &tg.UpdateNewMessage{Message: &tg.Message{
		ID: 1, PeerID: &tg.PeerUser{UserID: 1}, Media: &tg.MessageMediaEmpty{}, Message: "текст",
	}}})
	_ = hnd.Handle(t.Context(), &tg.UpdateShort{Update: &tg.UpdateNewMessage{Message: &tg.Message{
		ID: 2, PeerID: &tg.PeerUser{UserID: 1}, Media: &tg.MessageMediaEmpty{},
	}}})
	if !textCalled || !msgCalled {
		t.Error("Fallback с неизвестного медиа на текст/сообщение не сработал.")
	}
}

// TestClientRunOutsideRunAndPeerID Проверяет Client.Run вне Run, peerID и Errors.
func TestClientRunOutsideRunAndPeerID(t *testing.T) {
	const (
		tplWantErr = "Client.Run() вне процесса Run не вернул ошибку Runtime."
		tplPeer    = "peerID(%T): ожидалось %d, получено %d."
	)

	var (
		hnd *Client
		err error
	)

	hnd = newClientDispatcher()
	if err = hnd.Run(t.Context()); !errors.Is(err, Errors().Runtime.Anchor()) {
		t.Error(tplWantErr)
	}
	for _, tc := range []struct {
		peer tg.PeerClass
		want int64
	}{
		{&tg.PeerUser{UserID: 1}, 1},
		{&tg.PeerChat{ChatID: 2}, 2},
		{&tg.PeerChannel{ChannelID: 3}, 3},
		{nil, 0},
	} {
		if got := peerID(tc.peer); got != tc.want {
			t.Errorf(tplPeer, tc.peer, tc.want, got)
		}
	}
}

// TestClientDefaultAndEmptyBranches Проверяет ветки Default с ошибкой, пустые контексты и отсутствие подписчиков.
func TestClientDefaultAndEmptyBranches(t *testing.T) {
	const (
		errDefault = "ошибка Default клиента"
		tplNoErr   = "Ошибка Default не передана в ErrorHandler."
		tplChatID  = "ChatID() без сообщения должен возвращать 0."
		tplSender  = "Sender() для сервисного сообщения должен возвращать nil."
	)

	var (
		cli     *client.API
		gotErr  error
		gotChat int64
		gotUser *tg.User
		err     error
	)

	if cli, err = client.New(1, "hash"); err != nil {
		t.Fatalf("client.New() вернул ошибку: %v.", err)
	}
	// Сообщение без единого обработчика: invokeSubtypes=false, invoke=false, Default=nil.
	hnd := NewClient(cli)
	_ = hnd.Handle(t.Context(), textContainer("без обработчиков", 1, 1))
	// Default возвращает ошибку; сервисное сообщение даёт message=nil при update=UpdateNewMessage.
	hErr := NewClient(cli, WithErrorHandler(func(ctx Context, err error) { gotErr = err }))
	hErr.Default(func(ctx ClientContext, u tg.UpdateClass) error {
		gotChat = ctx.ChatID()
		gotUser = ctx.Sender()
		return errors.New(errDefault)
	})
	_ = hErr.Handle(t.Context(), &tg.UpdateShort{Update: &tg.UpdateNewMessage{
		Message: &tg.MessageService{ID: 1, PeerID: &tg.PeerUser{UserID: 5}},
	}})
	if gotErr == nil {
		t.Error(tplNoErr)
	}
	if gotChat != 0 {
		t.Error(tplChatID)
	}
	if gotUser != nil {
		t.Error(tplSender)
	}
}
