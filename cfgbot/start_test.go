package cfgbot

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/webnice/tba/v11/handlers"
	"github.com/webnice/tba/v11/testutil"
	"github.com/webnice/tba/v11/types"
)

// Тестовый журнал событий жизненного цикла.
type testLogger struct {
	errors []string
}

func (l *testLogger) Infof(string, ...any)    {}
func (l *testLogger) Noticef(string, ...any)  {}
func (l *testLogger) Warningf(string, ...any) {}
func (l *testLogger) Errorf(pattern string, args ...any) {
	l.errors = append(l.errors, pattern)
}
func (l *testLogger) Criticalf(string, ...any) {}

// TestStartSendOnly Режим Webhook="-" не запрашивает обновления, но обрабатывает внешние.
func TestStartSendOnly(t *testing.T) {
	const (
		fixtureMe   = `{"id":1,"is_bot":true,"first_name":"Бот","username":"testbot"}`
		tplStart    = "Start() вернул ошибку: %v."
		tplRequests = "Количество HTTP-запросов: ожидалось 1 (getMe), получено %d."
		tplUpdate   = "Обновление из Process() не дошло до обработчика."
	)
	var (
		mock *testutil.MockHTTPClient
		b    Interface
		got  chan string
		err  error
	)

	mock = testutil.NewMockHTTPClient().QueueJSON(fixtureMe)
	got = make(chan string, 1)
	b = New(WithHTTPClient(mock))
	b.Handlers()
	if err = b.Start(t.Context(), &Configuration{Token: "TOKEN", Webhook: "-"}); err != nil {
		t.Fatalf(tplStart, err)
	}
	b.Handlers().MessageText(func(_ handlers.BotContext, msg *types.Message) error {
		got <- msg.Text

		return nil
	})
	b.Process(&types.Update{UpdateID: 1, Message: &types.Message{Text: "внешнее"}})
	select {
	case text := <-got:
		if text != "внешнее" {
			t.Fatalf(tplUpdate)
		}
	case <-time.After(time.Second):
		t.Fatal(tplUpdate)
	}
	if len(mock.Requests()) != 1 {
		t.Fatalf(tplRequests, len(mock.Requests()))
	}
}

// TestStartWebhook Регистрация webhook с маркером sha256 токена.
func TestStartWebhook(t *testing.T) {
	const (
		fixtureMe = `{"id":1,"is_bot":true,"first_name":"Бот","username":"testbot"}`
		tplStart  = "Start() вернул ошибку: %v."
		tplURL    = "setWebhook URL: ожидался %q, получен %q."
	)
	var (
		mock   *testutil.MockHTTPClient
		b      Interface
		sum    [sha256.Size]byte
		values url.Values
		err    error
	)

	mock = testutil.NewMockHTTPClient().QueueJSON(fixtureMe).QueueJSON(`true`)
	b = New(WithHTTPClient(mock))
	if err = b.Start(t.Context(), &Configuration{
		Token:   "TOKEN",
		Webhook: "https://example.com/api/telegram/webhook",
	}); err != nil {
		t.Fatalf(tplStart, err)
	}
	sum = sha256.Sum256([]byte("TOKEN"))
	values, err = url.ParseQuery(mock.Bodies()[1])
	if err != nil {
		t.Fatalf(tplStart, err)
	}
	want := "https://example.com/api/telegram/webhook/" + hex.EncodeToString(sum[:])
	if values.Get("url") != want {
		t.Fatalf(tplURL, want, values.Get("url"))
	}
	if !strings.Contains(values.Get("allowed_updates"), "callback_query") {
		t.Fatalf(tplURL, "allowed_updates с callback_query", values.Get("allowed_updates"))
	}
}

// TestStartPolling Получение обновления через long polling.
func TestStartPolling(t *testing.T) {
	const (
		fixtureMe = `{"id":1,"is_bot":true,"first_name":"Бот","username":"testbot"}`
		tplStart  = "Start() вернул ошибку: %v."
		tplPoll   = "Обновление из long polling не дошло до обработчика."
	)
	var (
		mock   *testutil.MockHTTPClient
		b      Interface
		ctx    context.Context
		cancel context.CancelFunc
		got    chan int64
		err    error
	)

	mock = testutil.NewMockHTTPClient().
		QueueJSON(fixtureMe).
		QueueJSON(`{"url":""}`).
		QueueJSON("[" + testutil.FixtureUpdate + "]")
	ctx, cancel = context.WithCancel(t.Context())
	defer cancel()
	got = make(chan int64, 1)
	b = New(WithHTTPClient(mock))
	if err = b.Start(ctx, &Configuration{Token: "TOKEN", Webhook: ""}); err != nil {
		t.Fatalf(tplStart, err)
	}
	b.Handlers().MessageText(func(_ handlers.BotContext, msg *types.Message) error {
		got <- msg.MessageID

		return nil
	})
	select {
	case id := <-got:
		if id != 10 {
			t.Fatalf(tplPoll)
		}
	case <-time.After(2 * time.Second):
		t.Fatal(tplPoll)
	}
	cancel()
}

// TestLogOutFlagFile Выполнение LogOut только при наличии файла-флага.
func TestLogOutFlagFile(t *testing.T) {
	const (
		fixtureMe   = `{"id":1,"is_bot":true,"first_name":"Бот","username":"testbot"}`
		tplStart    = "Start() вернул ошибку: %v."
		tplLogOut   = "LogOut() вернул ошибку: %v."
		tplRemoved  = "Файл-флаг не удалён после LogOut()."
		tplNoSecond = "Повторный LogOut() без файла-флага не должен вызывать API logOut."
	)
	var (
		mock     *testutil.MockHTTPClient
		b        Interface
		flagPath string
		err      error
		n        int
	)

	flagPath = filepath.Join(t.TempDir(), "telegram-logout")
	if err = os.WriteFile(flagPath, []byte("1"), 0600); err != nil {
		t.Fatalf(tplStart, err)
	}
	mock = testutil.NewMockHTTPClient().
		QueueJSON(fixtureMe).
		QueueJSON(`{"url":""}`).
		QueueJSON(`true`).
		QueueJSON(`{"url":""}`)
	b = New(WithHTTPClient(mock))
	if err = b.Start(t.Context(), &Configuration{
		Token:          "TOKEN",
		Webhook:        "-",
		LogoutFlagFile: flagPath,
	}); err != nil {
		t.Fatalf(tplStart, err)
	}
	n = len(mock.Requests())
	if err = b.LogOut(); err != nil {
		t.Fatalf(tplLogOut, err)
	}
	if _, err = os.Stat(flagPath); !os.IsNotExist(err) {
		t.Fatal(tplRemoved)
	}
	if len(mock.Requests()) != n+2 {
		t.Fatalf(tplLogOut, "ожидались вызовы getWebhookInfo и logOut")
	}
	if err = b.LogOut(); err != nil {
		t.Fatalf(tplLogOut, err)
	}
	if len(mock.Requests()) != n+3 {
		t.Fatal(tplNoSecond)
	}
}
