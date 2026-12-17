package client

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/dcs"
	"github.com/gotd/td/tg"
	"go.uber.org/zap"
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

// TestCtxAndDeviceHelpers Проверяет контекст по умолчанию, профиль устройства, прокси и splitHostPort.
func TestCtxAndDeviceHelpers(t *testing.T) {
	const (
		tplFatalNew  = "New() вернул ошибку: %v."
		tplWrong     = "%s: ожидалось %v, получено %v."
		tplNilCtx    = "ctxOrBackground() вернул nil."
		tplCtxKeep   = "ctxOrBackground() не вернул заданный контекст."
		tplEmptyProf = "Профиль устройства по умолчанию пуст."
	)

	var (
		api *API
		dev telegram.DeviceConfig
		ctx context.Context
		h   string
		p   int
		err error
	)

	if api, err = New(1, "hash"); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	// Контекст nil заменяется фоновым, заданный сохраняется.
	if api.ctxOrBackground() == nil {
		t.Error(tplNilCtx)
	}
	ctx = t.Context()
	if api.WithContext(ctx).ctxOrBackground() != ctx {
		t.Error(tplCtxKeep)
	}
	// Профиль устройства по умолчанию.
	if dev = api.deviceOrDefault(); dev.DeviceModel == "" {
		t.Error(tplEmptyProf)
	}
	// Пользовательский профиль устройства.
	if api, err = New(1, "hash", WithDevice(telegram.DeviceConfig{DeviceModel: "CustomOS"})); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	if dev = api.deviceOrDefault(); dev.DeviceModel != "CustomOS" {
		t.Errorf(tplWrong, "DeviceModel", "CustomOS", dev.DeviceModel)
	}
	// Сведения о прокси SOCKS5 передаются в профиль устройства.
	if api, err = New(1, "hash", WithProxy("socks5://127.0.0.1:1080")); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	if dev = api.deviceOrDefault(); dev.Proxy.Address != "127.0.0.1" || dev.Proxy.Port != 1080 {
		t.Errorf(tplWrong, "Proxy", "127.0.0.1:1080", dev.Proxy)
	}
	// Сведения о MTProxy передаются в профиль устройства.
	if api, err = New(1, "hash", WithMTProxy("127.0.0.1:4443", bytes.Repeat([]byte{1}, 16))); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	if dev = api.deviceOrDefault(); dev.Proxy.Address != "127.0.0.1" || dev.Proxy.Port != 4443 {
		t.Errorf(tplWrong, "MTProxy", "127.0.0.1:4443", dev.Proxy)
	}
	// Адрес прокси без порта игнорируется.
	if api, err = New(1, "hash", WithProxy("socks5://127.0.0.1")); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	if dev = api.deviceOrDefault(); dev.Proxy.Address != "" {
		t.Errorf(tplWrong, "Proxy без порта", "", dev.Proxy.Address)
	}
	// Явно заданный прокси в профиле устройства не перезаписывается.
	if api, err = New(1, "hash",
		WithProxy("socks5://127.0.0.1:1080"),
		WithDevice(telegram.DeviceConfig{DeviceModel: "Custom", Proxy: tg.InputClientProxy{Address: "10.0.0.1", Port: 3128}}),
	); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	if dev = api.deviceOrDefault(); dev.Proxy.Address != "10.0.0.1" {
		t.Errorf(tplWrong, "Существующий Proxy", "10.0.0.1", dev.Proxy.Address)
	}
	// splitHostPort: корректный адрес, без порта, нечисловой порт.
	if h, p = splitHostPort("localhost:8080"); h != "localhost" || p != 8080 {
		t.Errorf(tplWrong, "splitHostPort", "localhost:8080", h)
	}
	if h, p = splitHostPort("localhost"); h != "" || p != 0 {
		t.Errorf(tplWrong, "splitHostPort без порта", "", h)
	}
	if h, p = splitHostPort("localhost:abc"); h != "localhost" || p != 0 {
		t.Errorf(tplWrong, "splitHostPort нечисловой порт", 0, p)
	}
}

// TestMakeClientVariants Проверяет все ветви создания gotd-клиента.
func TestMakeClientVariants(t *testing.T) {
	const (
		tplFatalNew = "New() вернул ошибку: %v."
		tplNil      = "makeClient() вернул nil."
	)

	var (
		opts [][]Option
		o    []Option
		api  *API
		err  error
	)

	opts = [][]Option{
		{WithResolver(dcs.Plain(dcs.PlainOptions{}))},
		{WithProxy("socks5://127.0.0.1:1080")},
		{WithNetworkFamily(networkFamilyTCP4)},
		{WithMTProxy("127.0.0.1:443", bytes.Repeat([]byte{1}, 16))},
		{WithLogger(zap.NewNop())},
		{WithRawOptions(func(o *telegram.Options) { o.NoUpdates = true })},
	}
	for _, o = range opts {
		if api, err = New(1, "hash", o...); err != nil {
			t.Fatalf(tplFatalNew, err)
		}
		if api.makeClient() == nil {
			t.Error(tplNil)
		}
	}
}

// TestRunLifecycle Проверяет процесс Run против локального MTProto-сервера tgtest:
// доступность API/Raw внутри Run, возврат ошибки колбэка и очистку состояния после завершения.
func TestRunLifecycle(t *testing.T) {
	const (
		errCallback = "ошибка колбэка Run"
		tplFatalNew = "New() вернул ошибку: %v."
		tplWantErr  = "Run() не вернул ошибку колбэка."
		tplFatalRun = "Run() вернул ошибку: %v."
		tplNilAfter = "API() или Raw() после Run должны возвращать nil."
		tplNilGotd  = "gotd() внутри Run вернул nil."
	)

	var (
		tc     *testCluster
		api    *API
		ctx    context.Context
		cancel context.CancelFunc
		err    error
	)

	tc = startTestCluster(t)
	if api, err = New(1, "hash", tc.opts...); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	// Ошибка колбэка прерывает Run и возвращается вызывающему.
	if err = api.Run(func(ctx context.Context) error {
		return errors.New(errCallback)
	}); err == nil {
		t.Error(tplWantErr)
	}
	if api.Raw() != nil || api.API() != nil {
		t.Error(tplNilAfter)
	}
	// Штатная работа до отмены контекста.
	if api, err = New(1, "hash", tc.opts...); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	ctx, cancel = context.WithCancel(t.Context())
	defer cancel()
	if err = api.WithContext(ctx).Run(func(ctx context.Context) error {
		if api.gotd() == nil {
			t.Error(tplNilGotd)
		}
		cancel()
		return nil
	}); err != nil {
		t.Fatalf(tplFatalRun, err)
	}
	if api.Raw() != nil || api.API() != nil {
		t.Error(tplNilAfter)
	}
}

// Сравниваемый тестовый обработчик обновлений.
type stubUpdateHandler struct {
	id int
}

// Handle Реализация интерфейса telegram.UpdateHandler.
func (stubUpdateHandler) Handle(ctx context.Context, u tg.UpdatesClass) error {
	return nil
}

// TestSetUpdateHandler Проверяет регистрацию обработчика обновлений:
// общий доступ через WithContext и приоритет над WithRawOptions.
func TestSetUpdateHandler(t *testing.T) {
	const (
		tplFatalNew = "New() вернул ошибку: %v."
		tplWrong    = "UpdateHandler в gotd-клиенте не совпадает с зарегистрированным."
		tplNilEarly = "До регистрации обработчик должен быть nil."
		tplNilCli   = "makeClient() вернул nil."
	)

	var (
		handler stubUpdateHandler
		other   stubUpdateHandler
		api     *API
		err     error
	)

	handler = stubUpdateHandler{id: 1}
	other = stubUpdateHandler{id: 2}
	if api, err = New(1, "hash"); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	if api.run.getUpdateHandler() != nil {
		t.Error(tplNilEarly)
	}
	api.SetUpdateHandler(handler)
	// Обработчик общий для handle WithContext.
	if api.WithContext(t.Context()).run.getUpdateHandler() != handler {
		t.Error(tplWrong)
	}
	// Приоритет над UpdateHandler из WithRawOptions.
	if api, err = New(1, "hash", WithRawOptions(func(o *telegram.Options) { o.UpdateHandler = other })); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	api.SetUpdateHandler(handler)
	if api.makeClient() == nil {
		t.Fatal(tplNilCli)
	}
}
