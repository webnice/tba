package client

import (
	"context"
	"net"
	"net/url"

	"github.com/gotd/td/session"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/dcs"
	"go.uber.org/zap"
	"golang.org/x/net/proxy"
)

// WithSessionDir Включает файловое хранилище сессии по указанному пути:
// авторизация сохраняется между запусками. По умолчанию сессия хранится
// только в памяти и теряется при завершении процесса.
func WithSessionDir(dir string) (ret Option) {
	ret = func(a *API) (err error) {
		a.session = &session.FileStorage{Path: dir}

		return
	}

	return
}

// WithSessionStorage Задаёт собственное хранилище сессии; применяется для
// хранения сессии в базе данных, секрет-хранилище, передачи между машинами.
func WithSessionStorage(storage telegram.SessionStorage) (ret Option) {
	ret = func(a *API) (err error) {
		a.session = storage

		return
	}

	return
}

// WithProxy Подключение к Telegram через прокси; поддерживается схема
// socks5://, например "socks5://203.0.113.10:1080".
func WithProxy(proxyURL string) (ret Option) {
	ret = func(a *API) (err error) {
		const argName = "WithProxy"

		var parsed *url.URL
		if parsed, err = url.Parse(proxyURL); err != nil {
			err = catalog.ConfigurationInvalid.Bind(argName + ": " + err.Error())

			return
		}
		if parsed.Scheme != "socks5" || parsed.Host == "" {
			err = catalog.ConfigurationInvalid.Bind(argName + `: адрес прокси должен иметь вид "socks5://хост:порт"`)

			return
		}
		a.proxy = parsed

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
		case networkFamilyTCP4, networkFamilyTCP6:
			a.family = family
		default:
			err = catalog.ConfigurationInvalid.Bind(argName + `: семейство протоколов должно быть "tcp4" или "tcp6"`)
		}

		return
	}

	return
}

// WithMTProxy Подключение через MTProto-прокси по адресу и секрету.
// Несовместима с опциями WithProxy и WithNetworkFamily.
func WithMTProxy(addr string, secret []byte) (ret Option) {
	ret = func(a *API) (err error) {
		const argName = "WithMTProxy"

		var resolver dcs.Resolver
		if resolver, err = dcs.MTProxy(addr, secret, dcs.MTProxyOptions{}); err != nil {
			err = catalog.ConfigurationInvalid.Bind(argName + ": " + err.Error())

			return
		}
		a.mtproxy = resolver
		a.mtpAddr = addr

		return
	}

	return
}

// WithDevice Задаёт профиль устройства, идентифицирующий клиент в запросах
// API (initConnection): модель устройства, версии системы и приложения,
// языковые параметры. По умолчанию применяется профиль официального
// клиента Telegram Desktop, неотличимый от него на стороне серверов
// Telegram.
func WithDevice(device telegram.DeviceConfig) (ret Option) {
	ret = func(a *API) (err error) {
		a.device = device

		return
	}

	return
}

// WithResolver Полная замена резолвера подключения gotd; применяется для
// кастомных транспортов, туннелей, тестовых контуров. Исключает настройку
// транспорта опциями WithProxy, WithNetworkFamily и WithMTProxy.
func WithResolver(resolver dcs.Resolver) (ret Option) {
	ret = func(a *API) (err error) {
		a.resolver = resolver
		a.resolverCustom = true

		return
	}

	return
}

// WithLogger Включает структурированное логирование событий клиента
// (переподключения, ошибки сессии). По умолчанию логирование выключено.
func WithLogger(logger *zap.Logger) (ret Option) {
	ret = func(a *API) (err error) {
		a.logger = logger

		return
	}

	return
}

// WithMiddlewares Регистрирует обёртки invoker gotd: метрики, tracing,
// контроль запросов. Выполняются в порядке регистрации.
func WithMiddlewares(mw ...telegram.Middleware) (ret Option) {
	ret = func(a *API) (err error) {
		a.middlewares = append(a.middlewares, mw...)

		return
	}

	return
}

// WithRawOptions Дополнительная настройка параметров gotd непосредственно
// перед созданием клиента; escape hatch ко всему набору telegram.Options.
// Обработчик обновлений, зарегистрированный методом SetUpdateHandler,
// применяется после этой функции.
func WithRawOptions(fn func(*telegram.Options)) (ret Option) {
	ret = func(a *API) (err error) {
		a.raw = fn

		return
	}

	return
}

// Создание резолвера подключения по настройкам транспорта.
func makeResolver(api *API) (ret dcs.Resolver) {
	switch {
	case api.mtproxy != nil:
		ret = api.mtproxy
	case api.proxy != nil:
		ret = dcs.Plain(dcs.PlainOptions{
			Dial:    makeProxyDial(api.proxy),
			Network: networkOrDefault(api.family),
		})
	default:
		ret = dcs.Plain(dcs.PlainOptions{Network: networkOrDefault(api.family)})
	}

	return
}

// Создание функции подключения через SOCKS5-прокси.
func makeProxyDial(proxyURL *url.URL) (ret dcs.DialFunc) {
	var (
		dialer proxy.Dialer
		auth   *proxy.Auth
	)

	if proxyURL.User != nil {
		auth = &proxy.Auth{}
		auth.User = proxyURL.User.Username()
		auth.Password, _ = proxyURL.User.Password()
	}
	// Ошибка создания диалера здесь невозможна: схема и адрес проверены опцией.
	dialer, _ = proxy.SOCKS5("tcp", proxyURL.Host, auth, proxy.Direct)
	ret = func(ctx context.Context, network, addr string) (net.Conn, error) {
		return dialer.Dial(network, addr)
	}

	return
}

// Семейство стека протоколов; пустая строка — стек по
// умолчанию операционной системы.
func networkOrDefault(family string) (ret string) {
	if family != "" {
		ret = family
	}

	return
}
