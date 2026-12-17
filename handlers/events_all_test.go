package handlers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/webnice/tba/v11/types"
)

// TestAllUpdateEventSources Проверяет регистрацию и срабатывание обработчиков
// для каждого поля types.Update через соответствующий метод *Handlers.
func TestAllUpdateEventSources(t *testing.T) {
	const (
		tplNoMethod = "Для поля Update.%s нет метода регистрации *Handlers."
		tplNotFired = "Обработчик события %s не вызван."
		tplWrongPtr = "Обработчик %s получил другой указатель payload."
	)

	var (
		updType  = reflect.TypeFor[types.Update]()
		hndType  = reflect.TypeFor[*Handlers]()
		errType  = reflect.TypeFor[error]()
		msgType  = reflect.TypeFor[types.Message]()
		userType = reflect.TypeFor[types.User]()
		hnd      *Handlers
		field    reflect.StructField
		method   reflect.Method
		upd      reflect.Value
		payload  reflect.Value
		called   bool
		ok       bool
		n        int
	)

	hnd = newTestHandlers(t)
	for n = range updType.NumField() {
		field = updType.Field(n)
		if field.Name == "UpdateID" {
			continue
		}
		if method, ok = hndType.MethodByName(field.Name); !ok {
			t.Errorf(tplNoMethod, field.Name)
			continue
		}
		upd = reflect.New(updType).Elem()
		upd.FieldByName("UpdateID").SetInt(int64(n + 1))
		payload = reflect.New(field.Type.Elem())
		if field.Type.Elem() == msgType {
			payload.Elem().FieldByName("MessageID").SetInt(1)
			payload.Elem().FieldByName("Chat").Set(reflect.ValueOf(types.Chat{ID: 100, Type: "private"}))
			payload.Elem().FieldByName("From").Set(reflect.ValueOf(&types.User{ID: 7, FirstName: "tester"}))
		} else if field.Type.Elem() == userType {
			payload.Elem().FieldByName("ID").SetInt(7)
		}
		upd.Field(n).Set(payload)
		called = false
		cb := reflect.MakeFunc(method.Type.In(1), func(args []reflect.Value) []reflect.Value {
			called = true
			if args[1].Pointer() != payload.Pointer() {
				t.Errorf(tplWrongPtr, field.Name)
			}

			return []reflect.Value{reflect.Zero(errType)}
		})
		method.Func.Call([]reflect.Value{reflect.ValueOf(hnd), cb})
		hnd.Process(upd.Addr().Interface().(*types.Update))
		if !called {
			t.Errorf(tplNotFired, field.Name)
		}
	}
}

// TestAllMessageSubtypeEvents Проверяет регистрацию и срабатывание всех подтипов контента сообщений.
func TestAllMessageSubtypeEvents(t *testing.T) {
	var hnd *Handlers

	hnd = newTestHandlers(t)
	// Текстовое сообщение.
	registerAndCheck(t, hnd, "MessageText", func(msg *types.Message) { msg.Text = "текст" })
	// Медиа-подтипы: имя метода совпадает с именем поля Message без префикса Message.
	for _, fieldName := range []string{
		"Photo", "Audio", "Document", "Sticker", "Video", "VideoNote", "Voice",
		"Poll", "Location", "Venue", "Contact", "Dice", "Game", "Invoice", "Checklist", "Story",
	} {
		name := fieldName
		registerAndCheck(t, hnd, "Message"+name, func(m *types.Message) {
			fv := reflect.ValueOf(m).Elem().FieldByName(name)
			if fv.Kind() == reflect.Slice {
				fv.Set(reflect.MakeSlice(fv.Type(), 1, 1))
			} else {
				fv.Set(reflect.New(fv.Type().Elem()))
			}
		})
	}
}

// registerAndCheck Регистрирует обработчик подтипа сообщения и проверяет его вызов.
func registerAndCheck(t *testing.T, hnd *Handlers, methodName string, fill func(*types.Message)) {
	t.Helper()

	const (
		tplNoMethod = "Метод %s не найден."
		tplNotFired = "Обработчик %s не вызван."
	)

	var (
		method reflect.Method
		ok     bool
		called bool
	)

	if method, ok = reflect.TypeFor[*Handlers]().MethodByName(methodName); !ok {
		t.Fatalf(tplNoMethod, methodName)
	}
	cb := reflect.MakeFunc(method.Type.In(1), func(args []reflect.Value) []reflect.Value {
		called = true

		return []reflect.Value{reflect.Zero(reflect.TypeFor[error]())}
	})
	method.Func.Call([]reflect.Value{reflect.ValueOf(hnd), cb})
	msg := &types.Message{
		MessageID: 1,
		Date:      testTime(),
		Chat:      types.Chat{ID: 100, Type: "private"},
		From:      &types.User{ID: 7},
	}
	fill(msg)
	hnd.Process(&types.Update{UpdateID: 1, Message: msg})
	if !called {
		t.Errorf(tplNotFired, methodName)
	}
}

// TestContextAllBranches Проверяет шорткаты контекста, userOf и chatIDOf для всех источников.
func TestContextAllBranches(t *testing.T) {
	const (
		tplWrong     = "%s: ожидалось %d, получено %d."
		tplWrongBool = "%s: ожидалось %v, получено %v."
		tplWrongText = "ProcessContext: ожидалось %q, получено %q."
		tplWrongUpd  = "Update() вернул другой указатель."
		tplWrongSend = "Sender() не совпал с userOf."
		tplWrongChat = "Chat() не совпал с message()."
	)

	var (
		user  = &types.User{ID: 42, FirstName: "u"}
		msg   = &types.Message{MessageID: 1, Date: testTime(), Chat: types.Chat{ID: 55, Type: "group"}, From: user, Text: "hi"}
		cases []struct {
			name string
			upd  *types.Update
			user bool
			chat int64
		}
		hnd *Handlers
	)

	cases = []struct {
		name string
		upd  *types.Update
		user bool
		chat int64
	}{
		{"Message", &types.Update{Message: msg}, true, 55},
		{"EditedMessage", &types.Update{EditedMessage: msg}, true, 55},
		{"ChannelPost", &types.Update{ChannelPost: msg}, true, 55},
		{"EditedChannelPost", &types.Update{EditedChannelPost: msg}, true, 55},
		{"BusinessMessage", &types.Update{BusinessMessage: msg}, true, 55},
		{"EditedBusinessMessage", &types.Update{EditedBusinessMessage: msg}, true, 55},
		{"GuestMessage", &types.Update{GuestMessage: msg}, true, 55},
		{"MessageNoFrom", &types.Update{Message: &types.Message{Chat: types.Chat{ID: 55}, From: user}}, true, 55},
		{"InlineQuery", &types.Update{InlineQuery: &types.InlineQuery{From: *user}}, true, 0},
		{"ChosenInlineResult", &types.Update{ChosenInlineResult: &types.ChosenInlineResult{From: *user}}, true, 0},
		{"CallbackQueryMessage", &types.Update{CallbackQuery: &types.CallbackQuery{From: *user, Message: *msg}}, true, 55},
		{"CallbackQueryInaccessible", &types.Update{CallbackQuery: &types.CallbackQuery{From: *user, Message: types.InaccessibleMessage{Chat: types.Chat{ID: 55}, MessageID: 1}}}, true, 55},
		{"CallbackQueryUnknown", &types.Update{CallbackQuery: &types.CallbackQuery{From: *user}}, true, 0},
		{"WidgetQuery", &types.Update{WidgetQuery: &types.WidgetQuery{From: *user}}, true, 0},
		{"SharedWidgetQuery", &types.Update{SharedWidgetQuery: &types.SharedWidgetQuery{From: *user}}, true, 0},
		{"ShippingQuery", &types.Update{ShippingQuery: &types.ShippingQuery{From: *user}}, true, 0},
		{"PreCheckoutQuery", &types.Update{PreCheckoutQuery: &types.PreCheckoutQuery{From: *user}}, true, 0},
		{"PurchasedPaidMedia", &types.Update{PurchasedPaidMedia: &types.PaidMediaPurchased{From: *user}}, true, 0},
		{"PollAnswerUser", &types.Update{PollAnswer: &types.PollAnswer{User: user}}, true, 0},
		{"PollAnswerVoter", &types.Update{PollAnswer: &types.PollAnswer{VoterChat: &types.Chat{ID: 55}}}, false, 0},
		{"ChatJoinRequest", &types.Update{ChatJoinRequest: &types.ChatJoinRequest{From: *user}}, true, 0},
		{"MyChatMember", &types.Update{MyChatMember: &types.ChatMemberUpdated{From: *user, Chat: types.Chat{ID: 55}}}, true, 55},
		{"ChatMember", &types.Update{ChatMember: &types.ChatMemberUpdated{From: *user, Chat: types.Chat{ID: 55}}}, true, 55},
		{"MessageReaction", &types.Update{MessageReaction: &types.MessageReactionUpdated{Chat: types.Chat{ID: 55}}}, false, 55},
		{"MessageReactionCount", &types.Update{MessageReactionCount: &types.MessageReactionCountUpdated{Chat: types.Chat{ID: 55}}}, false, 55},
		{"ChatBoost", &types.Update{ChatBoost: &types.ChatBoostUpdated{Chat: types.Chat{ID: 55}}}, false, 55},
		{"RemovedChatBoost", &types.Update{RemovedChatBoost: &types.ChatBoostRemoved{Chat: types.Chat{ID: 55}}}, false, 55},
		{"Empty", &types.Update{}, false, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := userOf(tc.upd); (got != nil) != tc.user {
				t.Errorf(tplWrongBool, "userOf != nil", tc.user, got != nil)
			} else if got != nil && got.ID != 42 {
				t.Errorf(tplWrong, "userOf.ID", 42, got.ID)
			}
			if got := chatIDOf(tc.upd); got != tc.chat {
				t.Errorf(tplWrong, "chatIDOf", tc.chat, got)
			}
			ectx := &eventContext{Context: t.Context(), update: tc.upd}
			if ectx.Update() != tc.upd {
				t.Error(tplWrongUpd)
			}
			if (ectx.Sender() != nil) != tc.user {
				t.Error(tplWrongSend)
			}
			if got := ectx.SenderID(); (got != 0) != tc.user {
				t.Errorf(tplWrong, "SenderID", 42, got)
			}
			if (ectx.Chat() != nil) != (tc.chat != 0 && ectx.message() != nil) {
				t.Error(tplWrongChat)
			}
		})
	}
	// ProcessContext прогоняет обновление через обработчик.
	hnd = newTestHandlers(t)
	var gotText string
	hnd.MessageText(func(ctx BotContext, m *types.Message) error {
		gotText = ctx.Text()
		return nil
	})
	hnd.ProcessContext(t.Context(), messageUpdate("ctx"))
	if gotText != "ctx" {
		t.Errorf(tplWrongText, "ctx", gotText)
	}
}

// TestWebhookSecretAndErrors Проверяет проверку секретного токена и ошибки HTTP-метода и разбора.
func TestWebhookSecretAndErrors(t *testing.T) {
	const (
		secret      = "my-secret"
		validBody   = `{"update_id":1,"message":{"message_id":1,"date":1700000000,"chat":{"id":100,"type":"private"},"text":"x"}}`
		tplFatalReq = "NewRequestWithContext() вернул ошибку: %v."
		tplWrong    = "%s: ожидался код %d, получен %d."
	)

	var (
		hnd *Handlers
		rec *httptest.ResponseRecorder
		req *http.Request
		err error
	)

	hnd = newTestHandlers(t)
	handler := hnd.WebhookHandler(WithSecretToken(secret))
	for _, tc := range []struct {
		name   string
		method string
		token  string
		body   string
		want   int
	}{
		{"Method", http.MethodGet, secret, validBody, http.StatusMethodNotAllowed},
		{"WrongSecret", http.MethodPost, "bad", validBody, http.StatusUnauthorized},
		{"BadJSON", http.MethodPost, secret, "{bad", http.StatusBadRequest},
		{"OK", http.MethodPost, secret, validBody, http.StatusNoContent},
	} {
		rec = httptest.NewRecorder()
		if req, err = http.NewRequestWithContext(t.Context(), tc.method, "/hook", strings.NewReader(tc.body)); err != nil {
			t.Fatalf(tplFatalReq, err)
		}
		req.Header.Set(headerSecretToken, tc.token)
		handler.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf(tplWrong, tc.name, tc.want, rec.Code)
		}
	}
}

// TestHandlersErrorsCatalog Проверяет справочник ошибок пакета.
func TestHandlersErrorsCatalog(t *testing.T) {
	const (
		tplNil     = "Errors() вернул nil."
		errDefault = "ошибка в stderr"
	)

	var hnd *Handlers

	if Errors() == nil {
		t.Fatal(tplNil)
	}
	// Ошибка без ErrorHandler пишется в stderr (ветка onError по умолчанию).
	hnd = newTestHandlers(t)
	hnd.Message(func(ctx BotContext, m *types.Message) error {
		return errors.New(errDefault)
	})
	hnd.Process(messageUpdate("x"))
}

// TestUnknownUpdateAndDefaultError Проверяет обновление без полей и ошибку обработчика Default.
func TestUnknownUpdateAndDefaultError(t *testing.T) {
	const (
		errDef    = "ошибка Default бота"
		tplNoCall = "Default не вызван для пустого обновления."
		tplNoErr  = "Ошибка Default не передана в ErrorHandler."
	)

	var (
		hnd    *Handlers
		called bool
		gotErr error
	)

	hnd = newTestHandlers(t, WithErrorHandler(func(ctx Context, err error) { gotErr = err }))
	hnd.Default(func(ctx BotContext, u *types.Update) error {
		called = true
		return errors.New(errDef)
	})
	// Обновление без единого заполненного поля не совпадает ни с одним eventSource.
	hnd.Process(&types.Update{UpdateID: 999})
	if !called {
		t.Error(tplNoCall)
	}
	if gotErr == nil {
		t.Error(tplNoErr)
	}
}
