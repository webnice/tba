package bot

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/webnice/tba/v11/types"
)

// Тестовый логгер, сохраняющий отформатированные сообщения.
type testLogger struct {
	mux   sync.Mutex
	lines []string
}

// Printf Реализация интерфейса Logger.
func (l *testLogger) Printf(format string, args ...any) {
	l.mux.Lock()
	defer l.mux.Unlock()
	l.lines = append(l.lines, fmt.Sprintf(format, args...))
}

// Число сохранённых сообщений.
func (l *testLogger) count() (ret int) {
	l.mux.Lock()
	defer l.mux.Unlock()

	return len(l.lines)
}

// TestWithProxy Проверяет настройку прокси и ошибки её адреса.
func TestWithProxy(t *testing.T) {
	const (
		errBadURL   = "://bad-proxy"
		errNoHost   = "socks5://"
		proxyHTTP   = "http://127.0.0.1:8080"
		proxyHTTPS  = "https://127.0.0.1:8443"
		proxySOCKS  = "socks5://127.0.0.1:1080"
		tplWantErr  = "New(WithProxy(%q)) не вернул ошибку."
		tplFatalNew = "New(WithProxy(%q)) вернул ошибку: %v."
		tplWrong    = "Прокси транспорта: ожидалось %q, получено %q."
	)

	var (
		cases []string
		raw   string
		api   *API
		tr    *http.Transport
		req   *http.Request
		got   *url.URL
		err   error
	)

	// Некорректные адреса прокси отклоняются.
	for _, raw = range []string{errBadURL, errNoHost} {
		if _, err = New("TOKEN", WithProxy(raw)); err == nil {
			t.Errorf(tplWantErr, raw)
		}
	}
	// Корректные схемы прокси устанавливаются в транспорт по умолчанию.
	cases = []string{proxyHTTP, proxyHTTPS, proxySOCKS}
	req = httptest.NewRequest(http.MethodPost, "https://api.telegram.org/botTOKEN/getMe", nil)
	for _, raw = range cases {
		if api, err = New("TOKEN", WithProxy(raw)); err != nil {
			t.Fatalf(tplFatalNew, raw, err)
		}
		tr, _ = api.client.(*http.Client).Transport.(*http.Transport)
		if got, err = tr.Proxy(req); err != nil || got == nil || got.String() != raw {
			t.Errorf(tplWrong, raw, got)
		}
	}
}

// TestWithNetworkFamilyDial Проверяет прямой вызов API с принудительным семейством протоколов.
func TestWithNetworkFamilyDial(t *testing.T) {
	const (
		tplFatalSrv = "Создание тестового сервера: %v."
		tplFatalNew = "New() вернул ошибку: %v."
		tplFatalGet = "GetMe() вернул ошибку: %v."
		tplWrongID  = "Идентификатор бота: ожидалось 7, получено %d."
	)

	var (
		srv *httptest.Server
		api *API
		me  types.BotFullInfo
		err error
	)

	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"ok":true,"result":{"id":7,"is_bot":true,"first_name":"bot"}}`))
	}))
	defer srv.Close()
	// Вызов без WithHTTPClient задействует makeHTTPClient с DialContext по семейству tcp4.
	if api, err = New("TOKEN", WithEndpoint(srv.URL+"/bot%s/%s", srv.URL+"/file/bot%s/%s"), WithNetworkFamily(networkFamilyTCP4)); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	if me, err = api.GetMe(); err != nil {
		t.Fatalf(tplFatalGet, err)
	}
	if me.ID != 7 {
		t.Errorf(tplWrongID, me.ID)
	}
}

// TestWithSendLimiterAndLogger Проверяет подключение лимитера и логгера.
func TestWithSendLimiterAndLogger(t *testing.T) {
	const (
		errNetwork    = "сбой соединения"
		tplFatalNew   = "New() вернул ошибку: %v."
		tplFatalGetMe = "GetMe() вернул ошибку: %v."
		tplNoLog      = "Ожидалась запись в логгер при повторе сетевого вызова."
		tplLogMessage = "сообщение %d"
	)

	var (
		m      *mockServer
		logger *testLogger
		api    *API
		lim    *SendLimiter
		err    error
	)

	m = newMockServer(`{"ok":true,"result":{"id":1,"is_bot":true,"first_name":"bot"}}`)
	defer m.close()
	logger = &testLogger{}
	lim = NewSendLimiter(0, 0)
	if api, err = New("TOKEN",
		WithEndpoint(m.endpoint(), m.endpoint()),
		WithHTTPClient(&flakyClient{err: errors.New(errNetwork), ok: m.srv.Client()}),
		WithRetry(2, time.Millisecond),
		WithSendLimiter(lim),
		WithLogger(logger),
	); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	if _, err = api.GetMe(); err != nil {
		t.Fatalf(tplFatalGetMe, err)
	}
	if len(logger.lines) == 0 {
		t.Error(tplNoLog)
	}
	// Клиент без логгера не выполняет запись.
	if api, err = New("TOKEN"); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	api.logf(tplLogMessage, 1)
}

// TestVersion Проверяет версию поддерживаемого Bot API.
func TestVersion(t *testing.T) {
	const (
		wantVersion = "10.5"
		tplWrong    = "Version(): ожидалось %q, получено %q."
	)

	var (
		api *API
		got string
		err error
	)

	if api, err = New("TOKEN"); err != nil {
		t.Fatalf("New() вернул ошибку: %v.", err)
	}
	if got = api.Version(); got != wantVersion {
		t.Errorf(tplWrong, wantVersion, got)
	}
}
