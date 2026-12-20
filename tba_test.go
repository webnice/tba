package tba_test

import (
	"testing"

	tba "github.com/webnice/tba/v11"
	"github.com/webnice/tba/v11/bot"
	"github.com/webnice/tba/v11/client"
	"github.com/webnice/tba/v11/handlers"
	"github.com/webnice/tba/v11/types"
)

// TestNewBot Проверяет создание клиента Bot API через фасад.
func TestNewBot(t *testing.T) {
	const (
		tplFatalNew = "NewBot() вернул неожиданную ошибку: %v."
		tplFatalNil = "NewBot() вернул nil-клиент."
		tplWantErr  = "NewBot() с некорректной опцией не вернул ошибку."
	)

	var (
		api *bot.API
		err error
	)

	if api, err = tba.NewBot("TOKEN"); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	if api == nil {
		t.Fatal(tplFatalNil)
	}
	// Ошибка опции прокси пробрасывается вызывающему.
	if _, err = tba.NewBot("TOKEN", bot.WithProxy("://bad")); err == nil {
		t.Fatal(tplWantErr)
	}
}

// TestNewClient Проверяет создание клиента Client API через фасад.
func TestNewClient(t *testing.T) {
	const (
		tplFatalNew = "NewClient() вернул неожиданную ошибку: %v."
		tplFatalNil = "NewClient() вернул nil-клиент."
		tplWantErr  = "NewClient() с некорректной опцией не вернул ошибку."
	)

	var (
		api *client.API
		err error
	)

	if api, err = tba.NewClient(1, "hash"); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	if api == nil {
		t.Fatal(tplFatalNil)
	}
	// Ошибка опции сети пробрасывается вызывающему.
	if _, err = tba.NewClient(1, "hash", client.WithNetworkFamily("udp")); err == nil {
		t.Fatal(tplWantErr)
	}
}

// TestNewHandlers Проверяет создание диспетчера событий Bot API через фасад.
func TestNewHandlers(t *testing.T) {
	const (
		tplFatalNew = "NewBot() вернул неожиданную ошибку: %v."
		tplFatalNil = "NewHandlers() вернул nil-диспетчер."
	)

	var (
		api *bot.API
		hnd *handlers.Handlers
		err error
	)

	if api, err = tba.NewBot("TOKEN"); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	if hnd = tba.NewHandlers(api); hnd == nil {
		t.Fatal(tplFatalNil)
	}
}

// TestNewClientHandlers Проверяет создание диспетчера событий Client API через фасад.
func TestNewClientHandlers(t *testing.T) {
	const (
		tplFatalNew = "NewClient() вернул неожиданную ошибку: %v."
		tplFatalNil = "NewClientHandlers() вернул nil-диспетчер."
	)

	var (
		cli *client.API
		hnd *handlers.Client
		err error
	)

	if cli, err = tba.NewClient(1, "hash"); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	if hnd = tba.NewClientHandlers(cli); hnd == nil {
		t.Fatal(tplFatalNil)
	}
}

// TestRef Проверяет помощник создания указателей.
func TestRef(t *testing.T) {
	const (
		tplWrong       = "Ref(%d): ожидалось значение %d, получено %d."
		tplWrongChatID = "Ref(ChatID): получен некорректный указатель %v."
	)

	var (
		val *int
		cid *types.ChatID
	)

	if val = tba.Ref(42); val == nil || *val != 42 {
		t.Errorf(tplWrong, 42, 42, val)
	}
	if cid = tba.Ref(types.ChatID{ID: 100}); cid == nil || cid.ID != 100 {
		t.Errorf(tplWrongChatID, cid)
	}
}

// TestVersion Проверяет версию библиотеки.
func TestVersion(t *testing.T) {
	const (
		wantVersion = "11.1.2"
		tplWrong    = "Version(): ожидалось %q, получено %q."
	)

	var got string

	if got = tba.Version(); got != wantVersion {
		t.Errorf(tplWrong, wantVersion, got)
	}
}
