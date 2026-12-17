package client

import (
	"context"
	"net"
	"strconv"

	"github.com/gotd/log/logzap"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/tg"
)

// New Создаёт клиент Client API по идентификатору и хэшу приложения и
// необязательным опциям. Сетевые вызовы не выполняются: соединение
// устанавливается методом Run. Запросы API по умолчанию идентифицируют
// клиент как официальный Telegram Desktop (опция WithDevice); сведения о
// настроенном прокси передаются в initConnection автоматически.
func New(appID int, appHash string, opt ...Option) (api *API, err error) {
	var (
		cur Option
	)

	api = &API{appID: appID, appHash: appHash, run: &runState{}}
	// Применение опций настройки.
	for _, cur = range opt {
		if err = cur(api); err != nil {
			return
		}
	}
	// Проверка конфликтов опций конфигурации транспорта.
	if api.resolverCustom && (api.proxy != nil || api.family != "" || api.mtproxy != nil) {
		err = catalog.ConfigurationConflict.Bind("WithResolver", "WithProxy/WithNetworkFamily/WithMTProxy")

		return
	}

	return
}

// WithContext Возвращает связанный с контекстом handle клиента; процесс Run
// выполняется с переданным контекстом — отмена, дедлайны, tracing.
// Исходный клиент не изменяется, конкурентное использование безопасно.
// Контекст nil допускается и означает отсутствие контекста.
func (api *API) WithContext(ctx context.Context) (ret *API) {
	var (
		hnd API
	)

	hnd = *api
	hnd.ctx = ctx
	ret = &hnd

	return
}

// Run Запускает процесс клиента: соединение с Telegram, восстановление
// сессии, приём обновлений. Функция fn выполняется после установки
// соединения; её завершение с ошибкой завершает процесс, nil — продолжает
// до отмены контекста. Конкурентные вызовы Run не допускаются.
func (api *API) Run(fn func(ctx context.Context) error) (err error) {
	var (
		cli *telegram.Client
		ctx = api.ctxOrBackground()
	)

	cli = api.makeClient()
	api.run.setCurrent(cli)
	defer api.run.setCurrent(nil)
	err = cli.Run(ctx, func(ctx context.Context) error {
		return fn(ctx)
	})

	return
}

// API Возвращает клиент вызовов Client API текущего процесса Run; результат
// вызовов — доменные типы пакета tg зависимости gotd. Вне процесса Run
// возвращает nil: вызовы выполняются только внутри fn метода Run.
func (api *API) API() (ret *tg.Client) {
	if cli := api.run.currentClient(); cli != nil {
		ret = cli.API()
	}

	return
}

// Raw Возвращает текущий gotd-клиент процесса Run — свободный доступ к
// полному набору возможностей зависимости: Telegram API, авторизация,
// скачивание и загрузка файлов. Вне процесса Run возвращает nil.
func (api *API) Raw() (ret *telegram.Client) {
	ret = api.run.currentClient()

	return
}

// Version Возвращает версию зависимости gotd/td и номер поддерживаемого
// слоя MTProto (Layer).
func (api *API) Version() (gotd string, layer int) {
	gotd, layer = GotdVersion, tg.Layer

	return
}

// Auth Возвращает помощник авторизации текущего процесса Run.
func (api *API) Auth() (ret *Auth) {
	ret = &Auth{api: api}

	return
}

// SetUpdateHandler Регистрирует обработчик входящих обновлений MTProto.
// Применяется ко всем handle клиента при создании gotd-клиента в методе Run;
// имеет приоритет над UpdateHandler, заданным через WithRawOptions.
func (api *API) SetUpdateHandler(h telegram.UpdateHandler) {
	api.run.mux.Lock()
	defer api.run.mux.Unlock()
	api.run.updateHandler = h
}

// Контекст процесса Run; nil заменяется фоновым контекстом
// во внутренней точке вызова (требование транспорта gotd), публичная
// семантика — «контекста нет».
func (api *API) ctxOrBackground() (ret context.Context) {
	if ret = api.ctx; ret == nil {
		ret = context.Background()
	}

	return
}

// Профиль устройства запросов API: заданный опцией WithDevice либо
// эмуляция официального клиента Telegram Desktop по умолчанию. Сведения о
// настроенном прокси передаются в initConnection, как у официальных
// клиентов.
func (api *API) deviceOrDefault() (ret telegram.DeviceConfig) {
	var (
		host string
		port int
	)

	ret = api.device
	if ret.DeviceModel == "" {
		// Профиль по умолчанию — как у официального Telegram Desktop.
		ret = telegram.DeviceTDesktopWindows()
	}
	// Передача сведений о прокси в initConnection при их отсутствии в профиле.
	if ret.Proxy.Address == "" && ret.Proxy.Port == 0 {
		if host, port = api.proxyReport(); host != "" {
			ret.Proxy = tg.InputClientProxy{Address: host, Port: port}
		}
	}

	return
}

// Адрес настроенного прокси для передачи в initConnection.
func (api *API) proxyReport() (host string, port int) {
	switch {
	case api.mtpAddr != "":
		host, port = splitHostPort(api.mtpAddr)
	case api.proxy != nil:
		host, port = splitHostPort(api.proxy.Host)
	}

	return
}

// Разделение адреса «хост:порт»; ошибка разбора игнорируется: значение
// применяется только для сведений прокси в initConnection.
func splitHostPort(addr string) (host string, port int) {
	var (
		pstr string
		err  error
	)

	if host, pstr, err = net.SplitHostPort(addr); err == nil {
		port, _ = strconv.Atoi(pstr)
	}

	return
}

// Создание gotd-клиента по настройкам.
func (api *API) makeClient() (ret *telegram.Client) {
	var (
		opt telegram.Options
		h   telegram.UpdateHandler
	)

	opt = telegram.Options{
		SessionStorage: api.session,
		Middlewares:    api.middlewares,
		Device:         api.deviceOrDefault(),
	}
	if api.resolverCustom {
		opt.Resolver = api.resolver
	} else if api.proxy != nil || api.family != "" || api.mtproxy != nil {
		opt.Resolver = makeResolver(api)
	}
	if api.logger != nil {
		opt.Logger = logzap.New(api.logger)
	}
	if api.raw != nil {
		api.raw(&opt)
	}
	// Обработчик обновлений диспетчера событий применяется после WithRawOptions.
	if h = api.run.getUpdateHandler(); h != nil {
		opt.UpdateHandler = h
	}
	ret = telegram.NewClient(api.appID, api.appHash, opt)

	return
}

// Установка текущего gotd-клиента процесса Run.
func (s *runState) setCurrent(cli *telegram.Client) {
	s.mux.Lock()
	s.current = cli
	s.mux.Unlock()
}

// Текущий gotd-клиент процесса Run; nil вне Run.
func (api *API) gotd() (ret *telegram.Client) {
	ret = api.run.currentClient()

	return
}

// Текущий gotd-клиент; nil вне Run.
func (s *runState) currentClient() (ret *telegram.Client) {
	s.mux.RLock()
	ret = s.current
	s.mux.RUnlock()

	return
}

// Зарегистрированный обработчик входящих обновлений; nil, если не задан.
func (s *runState) getUpdateHandler() (ret telegram.UpdateHandler) {
	s.mux.RLock()
	ret = s.updateHandler
	s.mux.RUnlock()

	return
}
