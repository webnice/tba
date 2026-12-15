package bot

import (
	"context"
	"net"
	"net/http"
	"net/url"
	"time"
)

// New Создаёт клиент Bot API по токену бота и необязательным опциям.
// Сетевые вызовы не выполняются.
func New(token string, opt ...Option) (api *API, err error) {
	var (
		cur Option
	)

	api = &API{
		token:        token,
		endpointApi:  defaultEndpointApi,
		endpointFile: defaultEndpointFile,
		floodRetry:   true,
	}
	// Применение опций настройки.
	for _, cur = range opt {
		if err = cur(api); err != nil {
			return
		}
	}
	// Проверка конфликтов опций конфигурации транспорта.
	if api.customClient && (api.proxy != nil || api.family != "") {
		err = catalog.ConfigurationConflict.Bind("WithHTTPClient", "WithProxy/WithNetworkFamily")
		return
	}
	// Создание HTTP-клиента по умолчанию с настройками транспорта.
	if api.client == nil {
		api.client = makeHTTPClient(api.proxy, api.family)
	}

	return
}

// WithEndpoint Заменяет шаблоны адресов методов и файлов API; каждый шаблон
// содержит два аргумента: токен бота и имя метода или путь файла.
// Применяется для локального сервера Telegram или шлюза, например
// "https://tg.webdesk.ru/bot%s/%s" и "https://tg.webdesk.ru/file/bot%s/%s".
func WithEndpoint(api, file string) (ret Option) {
	ret = func(a *API) (err error) {
		a.endpointApi = api
		a.endpointFile = file

		return
	}

	return
}

// WithProxy Подключение к Telegram через прокси; поддерживаются адреса
// http://, https:// и socks5://, например "socks5://192.168.1.75:10801".
func WithProxy(proxyURL string) (ret Option) {
	ret = func(a *API) (err error) {
		const argName = "WithProxy"

		if a.proxy, err = url.Parse(proxyURL); err != nil {
			err = catalog.ConfigurationInvalid.Bind(argName + ": " + err.Error())
			return
		}
		if a.proxy.Scheme == "" || a.proxy.Host == "" {
			err = catalog.ConfigurationInvalid.Bind(argName + ": адрес прокси должен содержать схему и хост")
		}

		return
	}

	return
}

// WithNetworkFamily Принудительный выбор стека протоколов при проблемах одного
// из стеков на стороне Telegram: "tcp4" или "tcp6".
func WithNetworkFamily(family string) (ret Option) {
	ret = func(a *API) (err error) {
		const argName = "WithNetworkFamily"

		switch family {
		case networkFamilyTcp4, networkFamilyTcp6:
			a.family = family
		default:
			err = catalog.ConfigurationInvalid.Bind(argName + `: семейство протоколов должно быть "tcp4" или "tcp6"`)
		}

		return
	}

	return
}

// WithHTTPClient Полная замена HTTP-клиента. Принимает интерфейс HTTPClient —
// подходит *http.Client с любым транспортом: AWS Lambda, корпоративные прокси,
// свои центры сертификации, unix-сокеты, моки в тестах.
// Несовместима с опциями WithProxy и WithNetworkFamily.
func WithHTTPClient(client HTTPClient) (ret Option) {
	ret = func(a *API) (err error) {
		a.client = client
		a.customClient = true

		return
	}

	return
}

// WithFloodRetry Управляет ожиданием и повтором запроса при превышении лимита
// частоты (код 429). По умолчанию включено: клиент ждёт Retry-After и повторяет
// запрос; отключение — WithFloodRetry(false).
func WithFloodRetry(wait bool) (ret Option) {
	ret = func(a *API) (err error) {
		a.floodRetry = wait

		return
	}

	return
}

// WithSendLimiter Включает проактивный лимитер скорости отправки — защиту от
// превышения лимитов при массовых рассылках. По умолчанию лимитер выключен.
func WithSendLimiter(limiter *SendLimiter) (ret Option) {
	ret = func(a *API) (err error) {
		a.limiter = limiter

		return
	}

	return
}

// WithRetry Включает повторные попытки при сетевых сбоях с экспоненциальной
// задержкой: base, 2×base, 4×base… с ограничением в 30 секунд на попытку.
// По умолчанию повторы выключены. Повторяются только сетевые ошибки, ошибки
// Bot API не повторяются.
func WithRetry(attempts int, base time.Duration) (ret Option) {
	ret = func(a *API) (err error) {
		const argName = "WithRetry"

		switch {
		case attempts < 1:
			err = catalog.ConfigurationInvalid.Bind(argName + ": число попыток должно быть не менее одной")
		case base <= 0:
			err = catalog.ConfigurationInvalid.Bind(argName + ": базовая задержка должна быть положительной")
		default:
			a.retry = &retryConfiguration{attempts: attempts, base: base}
		}

		return
	}

	return
}

// WithLogger Включает логирование служебных событий клиента: повторы запросов
// и ожидания лимитера. По умолчанию логирование выключено.
func WithLogger(logger Logger) (ret Option) {
	ret = func(a *API) (err error) {
		a.logger = logger

		return
	}

	return
}

// WithContext Возвращает связанный с контекстом handle клиента; методы handle
// выполняют вызовы с переданным контекстом — отмена, дедлайны, tracing.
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

// makeHTTPClient Создание HTTP-клиента по умолчанию с настройками прокси
// и семейства протоколов.
func makeHTTPClient(proxy *url.URL, family string) (ret *http.Client) {
	var (
		transport *http.Transport
		dialer    net.Dialer
	)

	transport = http.DefaultTransport.(*http.Transport).Clone()
	if family != "" {
		transport.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
			return dialer.DialContext(ctx, family, addr)
		}
	}
	if proxy != nil {
		transport.Proxy = http.ProxyURL(proxy)
	}
	ret = &http.Client{Transport: transport, Timeout: defaultHTTPTimeout}

	return
}

// logf Запись служебного сообщения в логгер; при отключённом логгере — ничего.
func (api *API) logf(format string, args ...any) {
	if api.logger != nil {
		api.logger.Printf(format, args...)
	}
}
