package client

import (
	"errors"
	"testing"
)

// TestNewDefault Чистый конструктор без опций: клиент создаётся без сети.
func TestNewDefault(t *testing.T) {
	var (
		api *API
		err error
	)

	if api, err = New(1, "hash"); err != nil {
		t.Fatalf("New() вернул ошибку: %v.", err)
	}
	if api == nil {
		t.Fatal("New() вернул nil.")
	}
	if api.appID != 1 || api.appHash != "hash" {
		t.Fatalf("Неверные параметры приложения: id=%d hash=%q.", api.appID, api.appHash)
	}
}

// TestWithProxyInvalid Некорректный адрес прокси отклоняется.
func TestWithProxyInvalid(t *testing.T) {
	var (
		err error
	)

	if _, err = New(1, "hash", WithProxy("http://proxy")); err == nil {
		t.Fatal("Ожидалась ошибка схемы прокси.")
	}
	if _, err = New(1, "hash", WithProxy("socks5:")); err == nil {
		t.Fatal("Ожидалась ошибка адреса прокси.")
	}
}

// TestWithNetworkFamilyInvalid Некорректное семейство протоколов отклоняется.
func TestWithNetworkFamilyInvalid(t *testing.T) {
	var (
		err error
	)

	if _, err = New(1, "hash", WithNetworkFamily("udp")); err == nil {
		t.Fatal("Ожидалась ошибка семейства протоколов.")
	}
}

// TestConfigurationConflict Ручной резолвер несовместим с настройкой транспорта.
func TestConfigurationConflict(t *testing.T) {
	var (
		err error
	)

	if _, err = New(1, "hash", WithResolver(nil), WithProxy("socks5://127.0.0.1:1")); err == nil {
		t.Fatal("Ожидалась ошибка конфликта опций.")
	}
	if !errors.Is(err, Errors().ConfigurationConflict.Anchor()) {
		t.Fatalf("Ошибка не из справочника: %v.", err)
	}
}

// TestWithContext Контекст не изменяет исходный клиент.
func TestWithContext(t *testing.T) {
	var (
		api *API
		hnd *API
		err error
	)

	if api, err = New(1, "hash"); err != nil {
		t.Fatalf("New() вернул ошибку: %v.", err)
	}
	hnd = api.WithContext(t.Context())
	if hnd == api {
		t.Fatal("WithContext() вернул исходный клиент.")
	}
	if api.ctx != nil {
		t.Fatal("Исходный клиент получил контекст.")
	}
	if hnd.ctx == nil {
		t.Fatal("Handle не получил контекст.")
	}
}

// TestVersion Версия зависимости и слоя MTProto.
func TestVersion(t *testing.T) {
	var (
		api   *API
		gotd  string
		layer int
		err   error
	)

	if api, err = New(1, "hash"); err != nil {
		t.Fatalf("New() вернул ошибку: %v.", err)
	}
	gotd, layer = api.Version()
	if gotd != GotdVersion {
		t.Fatalf("Версия gotd: ожидалось %q, получено %q.", GotdVersion, gotd)
	}
	if layer != 237 {
		t.Fatalf("Layer: ожидалось 237, получено %d.", layer)
	}
}

// TestAPIOutsideRun Вне процесса Run клиент вызовов недоступен.
func TestAPIOutsideRun(t *testing.T) {
	var (
		api *API
		err error
	)

	if api, err = New(1, "hash"); err != nil {
		t.Fatalf("New() вернул ошибку: %v.", err)
	}
	if api.API() != nil {
		t.Fatal("API() вне Run должен возвращать nil.")
	}
	if api.Raw() != nil {
		t.Fatal("Raw() вне Run должен возвращать nil.")
	}
}
