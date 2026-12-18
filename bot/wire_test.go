package bot

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/webnice/tba/v11/testutil"
	"github.com/webnice/tba/v11/types"
)

// TestWireSendPoll64BitDates Перенос сценария v10 (configs_test.go): даты
// закрытия опроса и сроки приглашений — 64-битные Unix-timestamp в теле
// запроса.
func TestWireSendPoll64BitDates(t *testing.T) {
	const (
		tplWrongValue  = "параметр %q: ожидалось %q, получено %q."
		tplNoRequest   = "запрос не принят моком."
		tplWrongMethod = "метод запроса: ожидался POST, получен %s."
	)

	var (
		mock *testutil.MockHTTPClient
		api  *API
		req  *http.Request
		body string
		err  error
	)

	mock = testutil.NewMockHTTPClient().QueueJSON(testutil.FixtureMessage)
	if api, err = New("TOKEN", WithHTTPClient(mock)); err != nil {
		t.Fatalf("New() вернул ошибку: %v.", err)
	}
	if _, err = api.SendPoll(SendPollRequest{
		ChatID:    types.ChatID{ID: 100},
		Question:  "вопрос",
		Options:   []types.InputPollOption{{Text: "да"}, {Text: "нет"}},
		CloseDate: ptrOf(int64(2000000000)),
	}); err != nil {
		t.Fatalf("SendPoll() вернул ошибку: %v.", err)
	}
	if len(mock.Requests()) == 0 {
		t.Fatal(tplNoRequest)
	}
	req = mock.Requests()[0]
	if req.Method != http.MethodPost {
		t.Fatalf(tplWrongMethod, req.Method)
	}
	body = mock.Bodies()[0]
	if !strings.Contains(body, "close_date=2000000000") {
		t.Fatalf(tplWrongValue, "close_date", "2000000000", body)
	}
}

// TestWireGetUpdatesURL Перенос сценария v10 (bot_test.go): long polling
// формирует POST на адрес метода; смещением управляет сам поток — начинает
// с нуля и фиксирует по принятым обновлениям.
func TestWireGetUpdatesURL(t *testing.T) {
	const tplWrongURL = "адрес запроса: ожидался %q, получен %q."

	var (
		mock *testutil.MockHTTPClient
		api  *API
		flow *UpdatesFlow
		req  *http.Request
		url  string
		err  error
	)

	mock = testutil.NewMockHTTPClient().QueueJSON("[" + testutil.FixtureUpdate + "]")
	if api, err = New("TOKEN", WithHTTPClient(mock)); err != nil {
		t.Fatalf("New() вернул ошибку: %v.", err)
	}
	flow = api.Updates(GetUpdatesRequest{})
	defer flow.Stop()
	// Чтение из канала потока до первого ответа мока.
	<-flow.C
	req = mock.Requests()[0]
	url = req.URL.Scheme + "://" + req.URL.Host + req.URL.Path
	if url != "https://api.telegram.org/botTOKEN/getUpdates" {
		t.Fatalf(tplWrongURL, "https://api.telegram.org/botTOKEN/getUpdates", url)
	}
	// Тело запроса зафиксировано моком при приёме.
	if !strings.Contains(mock.Bodies()[0], "offset=0") {
		t.Fatalf("Параметр offset в теле запроса: %q.", mock.Bodies()[0])
	}
}

// TestWireReplyParametersOmitsZeroChatID Нулевой ChatID в ReplyParameters не сериализуется как chat_id=0.
func TestWireReplyParametersOmitsZeroChatID(t *testing.T) {
	const (
		tplWrongParam = "параметр reply_parameters: ожидался %s, получен %s."
		tplSend       = "SendMessage() вернул ошибку: %v."
	)
	var (
		mock *testutil.MockHTTPClient
		api  *API
		err  error
	)

	mock = testutil.NewMockHTTPClient().QueueJSON(testutil.FixtureMessage).QueueJSON(testutil.FixtureMessage)
	if api, err = New("TOKEN", WithHTTPClient(mock)); err != nil {
		t.Fatalf(tplSend, err)
	}
	if _, err = api.SendMessage(SendMessageRequest{
		ChatID:          ptrOf(types.ChatID{ID: 6137387948}),
		Text:            "ответ",
		ReplyParameters: &types.ReplyParameters{MessageID: 42},
	}); err != nil {
		t.Fatalf(tplSend, err)
	}
	if _, err = api.SendMessage(SendMessageRequest{
		ChatID:          ptrOf(types.ChatID{ID: 6137387948}),
		Text:            "ответ",
		ReplyParameters: &types.ReplyParameters{MessageID: 42, ChatID: types.ChatID{ID: 100}},
	}); err != nil {
		t.Fatalf(tplSend, err)
	}
	for n, want := range []string{`{"message_id":42}`, `{"message_id":42,"chat_id":100}`} {
		values, err := url.ParseQuery(mock.Bodies()[n])
		if err != nil {
			t.Fatalf(tplSend, err)
		}
		if got := values.Get("reply_parameters"); got != want {
			t.Fatalf(tplWrongParam, want, got)
		}
	}
}
