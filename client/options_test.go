package client

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"net"
	"net/url"
	"testing"

	"github.com/gotd/td/session"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/tg"
	"go.uber.org/zap"
)

// TestSessionOptions Проверяет опции хранилища сессии.
func TestSessionOptions(t *testing.T) {
	const (
		dir         = "/tmp/tba-session"
		tplFatalNew = "New() вернул ошибку: %v."
		tplWrong    = "Хранилище сессии не совпадает с ожидаемым."
	)

	var (
		st  *session.StorageMemory
		fs  *session.FileStorage
		ok  bool
		api *API
		err error
	)

	st = &session.StorageMemory{}
	if api, err = New(1, "hash", WithSessionDir(dir)); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	if fs, ok = api.session.(*session.FileStorage); !ok || fs.Path != dir {
		t.Error(tplWrong)
	}
	if api, err = New(1, "hash", WithSessionStorage(st)); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	if api.session != st {
		t.Error(tplWrong)
	}
}

// TestTransportOptions Проверяет валидацию прокси, MTProxy, семейства сети и прочие опции.
func TestTransportOptions(t *testing.T) {
	const (
		tplFatalNew = "New() вернул ошибку: %v."
		tplWantErr  = "%s: ожидалась ошибка опции."
		tplNoApply  = "Опции клиента не применились."
	)

	var (
		dev telegram.DeviceConfig
		api *API
		err error
	)

	if _, err = New(1, "hash", WithProxy("://bad")); err == nil {
		t.Errorf(tplWantErr, "WithProxy parse")
	}
	if _, err = New(1, "hash", WithMTProxy("127.0.0.1:443", []byte("short"))); err == nil {
		t.Errorf(tplWantErr, "WithMTProxy short secret")
	}
	if _, err = New(1, "hash", WithNetworkFamily("tcp6")); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	dev = telegram.DeviceConfig{DeviceModel: "TestDevice"}
	if api, err = New(1, "hash",
		WithMTProxy("127.0.0.1:443", bytes.Repeat([]byte{0x01}, 16)),
		WithDevice(dev),
		WithLogger(zap.NewNop()),
		WithMiddlewares(telegram.MiddlewareFunc(func(next tg.Invoker) telegram.InvokeFunc { return next.Invoke })),
		WithRawOptions(func(o *telegram.Options) { o.NoUpdates = true }),
	); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	if api.device.DeviceModel != "TestDevice" || api.logger == nil || len(api.middlewares) != 1 || api.raw == nil {
		t.Error(tplNoApply)
	}
}

// TestMakeResolverAndProxyDial Проверяет построение резолверов и SOCKS5-подключение с авторизацией и без.
func TestMakeResolverAndProxyDial(t *testing.T) {
	const (
		tplFatal    = "Подготовка теста: %v."
		tplDial     = "SOCKS5 Dial() вернул ошибку: %v."
		tplResolver = "makeResolver() вернул nil."
		tplNetDef   = "networkOrDefault() вернул неверное значение."
		tplNoConn   = "Ожидалась ошибка подключения к 127.0.0.1:1."
	)

	var (
		ln   net.Listener
		api  *API
		raw  string
		u    *url.URL
		dial dcsDialFunc
		conn net.Conn
		err  error
	)

	ln = startFakeSOCKS5(t)
	// Все три ветви makeResolver.
	if api, err = New(1, "hash", WithProxy("socks5://"+ln.Addr().String())); err != nil {
		t.Fatalf(tplFatal, err)
	} else if makeResolver(api) == nil {
		t.Error(tplResolver)
	}
	if api, err = New(1, "hash", WithMTProxy("127.0.0.1:443", bytes.Repeat([]byte{0xdd, 0x01}, 8))); err != nil {
		t.Fatalf(tplFatal, err)
	} else if makeResolver(api) == nil {
		t.Error(tplResolver)
	}
	if api, err = New(1, "hash", WithNetworkFamily(networkFamilyTCP4)); err != nil {
		t.Fatalf(tplFatal, err)
	} else if makeResolver(api) == nil {
		t.Error(tplResolver)
	}
	if networkOrDefault("") != "" || networkOrDefault("tcp4") != "tcp4" {
		t.Error(tplNetDef)
	}
	// Подключение через локальный SOCKS5-сервер без авторизации и с авторизацией.
	for _, raw = range []string{"socks5://" + ln.Addr().String(), "socks5://user:pass@" + ln.Addr().String()} {
		if u, err = url.Parse(raw); err != nil {
			t.Fatalf(tplFatal, err)
		}
		dial = makeProxyDial(u)
		if conn, err = dial(t.Context(), "tcp", "example.com:443"); err != nil {
			t.Errorf(tplDial, err)
			continue
		}
		_ = conn.Close()
	}
	// Ошибка подключения к недоступному прокси.
	if u, err = url.Parse("socks5://127.0.0.1:1"); err != nil {
		t.Fatalf(tplFatal, err)
	}
	if conn, err = makeProxyDial(u)(t.Context(), "tcp", "example.com:443"); err == nil {
		_ = conn.Close()
		t.Error(tplNoConn)
	}
}

// Псевдоним типа функции подключения для читаемости теста.
type dcsDialFunc = func(ctx context.Context, network, addr string) (net.Conn, error)

// Запуск локального SOCKS5-сервера, принимающего соединения с авторизацией и без неё.
func startFakeSOCKS5(t *testing.T) (ret net.Listener) {
	t.Helper()

	const tplFatal = "Listen SOCKS5: %v."

	var (
		ln  net.Listener
		err error
	)

	if ln, err = net.Listen("tcp", "127.0.0.1:0"); err != nil {
		t.Fatalf(tplFatal, err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		var (
			c   net.Conn
			err error
		)
		for {
			if c, err = ln.Accept(); err != nil {
				return
			}
			go serveSOCKS5Conn(c)
		}
	}()

	return ln
}

// Обработка одного SOCKS5-рукопожатия (RFC 1928 / RFC 1929).
func serveSOCKS5Conn(c net.Conn) {
	var (
		err     error
		hdr     [2]byte
		methods []byte
		authHdr [2]byte
		creds   []byte
		req     []byte
		atyp    byte
		domain  []byte
		chosen  byte
		r       *bufio.Reader
	)

	defer func() { _ = c.Close() }()
	r = bufio.NewReader(c)
	// Приветствие: версия и список методов.
	if _, err = io.ReadFull(r, hdr[:]); err != nil {
		return
	}
	methods = make([]byte, int(hdr[1]))
	if _, err = io.ReadFull(r, methods); err != nil {
		return
	}
	// Выбор метода: 0x00 (без авторизации) или 0x02 (логин/пароль).
	chosen = 0x00
	for _, m := range methods {
		if m == 0x02 {
			chosen = 0x02
			break
		}
	}
	if _, err = c.Write([]byte{0x05, chosen}); err != nil {
		return
	}
	if chosen == 0x02 {
		if _, err = io.ReadFull(r, authHdr[:]); err != nil {
			return
		}
		creds = make([]byte, int(authHdr[1])+1)
		if _, err = io.ReadFull(r, creds); err != nil {
			return
		}
		if _, err = c.Write([]byte{0x01, 0x00}); err != nil {
			return
		}
	}
	// Запрос CONNECT: VER, CMD, RSV, ATYP.
	if _, err = io.ReadFull(r, hdr[:]); err != nil {
		return
	}
	switch hdr[1] {
	case 0x01:
		req = make([]byte, net.IPv4len+2)
	case 0x03:
		if _, err = io.ReadFull(r, []byte{atyp}); err != nil {
			return
		}
		domain = make([]byte, int(atyp)+2)
		if _, err = io.ReadFull(r, domain); err != nil {
			return
		}
	case 0x04:
		req = make([]byte, net.IPv6len+2)
	}
	if req != nil {
		if _, err = io.ReadFull(r, req); err != nil {
			return
		}
	}
	// Успешный ответ CONNECT с адресом 127.0.0.1:80.
	_, _ = c.Write([]byte{0x05, 0x00, 0x00, 0x01, 127, 0, 0, 1, 0, 80})
}
