package cfgbot

import (
	"net/url"
	"strings"

	"github.com/webnice/tba/v11/bot"
)

// DefaultWebAppScriptURL Официальный адрес скрипта Telegram Web App.
const DefaultWebAppScriptURL = "https://telegram.org/js/telegram-web-app.js"

// Configuration Конфигурация телеграм бота.
type Configuration struct {
	// UriApi URI-адрес и шаблон обращения к API-серверу телеграм.
	// Используется при наличии локального сервера телеграм.
	// Первый %s — место вставки токена доступа, второй %s — место вставки команды API.
	// Пример: https://tg0.domain.tld/bot%s/%s
	// При указании шлюза скрипт Mini App загружается через него же: <схема>://<хост>/js/telegram-web-app.js.
	UriApi string `yaml:"UriApi"`

	// UriFile URI-адрес и шаблон точки доступа для загрузки файлов.
	// Первый %s — место вставки токена доступа, второй %s — место вставки пути и имени файла.
	// Пример: https://tg0.domain.tld/file/bot%s/%s
	UriFile string `yaml:"UriFile"`

	// LogoutFlagFile Файл-флаг выполнения команды LogOut для телеграм бота.
	// Применяется при смене сервера телеграм с официального облака на выделенный сервер и обратно.
	// После выполнения команды LogOut API становится недоступным на 10 минут, в течение которых
	// очищается файловый кеш на серверах телеграм.
	// Пример: /run/myservice/telegram-logout.file
	LogoutFlagFile string `yaml:"LogoutFlagFile"`

	// Token Токен телеграм бота.
	// Регистрация, настройка и выдача токена выполняются через бота @BotFather.
	Token string `yaml:"Token"`

	// Webhook URL-адрес для получения вызовов от серверов телеграм.
	// Если не указан, используется режим опроса серверов телеграм по таймеру (long polling).
	// Если указано «-», получение обновлений от серверов телеграм отключается.
	Webhook string `yaml:"Webhook"`

	// MiniAppUri Базовый URI-адрес размещения мини-приложений телеграм.
	MiniAppUri string `yaml:"MiniAppUri"`

	// NetworkFamily Семейство протоколов, используемое для транспорта TCP/IP при подключении к api.telegram.org.
	// Применяется при проблемах со связью на стороне телеграм (например, когда не работает IPv6).
	// Доступные значения:
	//   "tcp4" — только протокол IPv4;
	//   "tcp6" — только протокол IPv6;
	//   ""     — любой доступный протокол в соответствии с настройками операционной системы.
	NetworkFamily string `yaml:"NetworkFamily"`

	// Proxy Прокси-сервер для подключения к API-серверу телеграм (http://, https:// или socks5://).
	Proxy string `yaml:"Proxy"`
}

// WebAppScriptURL Адрес скрипта telegram-web-app.js для Mini App.
// Если в конфигурации указан шлюз UriApi, скрипт загружается через обратный прокси шлюза
// по адресу <схема>://<хост>/js/telegram-web-app.js, иначе — с официального адреса Telegram.
func (cfg *Configuration) WebAppScriptURL() (ret string) {
	const scriptPath = "/js/telegram-web-app.js"
	var (
		raw string
		u   *url.URL
		err error
	)

	ret = DefaultWebAppScriptURL
	if cfg == nil || strings.TrimSpace(cfg.UriApi) == "" {
		return
	}
	// Подстановка %s в шаблоне адреса не является валидным URL-экранированием, заменяем её для разбора.
	raw = strings.ReplaceAll(strings.TrimSpace(cfg.UriApi), "%s", "x")
	if u, err = url.Parse(raw); err != nil || u.Scheme == "" || u.Host == "" {
		return
	}
	ret = u.Scheme + "://" + u.Host + scriptPath

	return
}

// Options Преобразование конфигурации в опции клиента Bot API.
// Проверка корректности значений опций выполняется при создании клиента bot.New.
func (cfg *Configuration) Options() (ret []bot.Option) {
	var uriFile string

	if cfg == nil {
		return
	}
	if cfg.UriApi != "" {
		uriFile = cfg.UriFile
		if uriFile == "" {
			uriFile = defaultEndpointFile
		}
		ret = append(ret, bot.WithEndpoint(cfg.UriApi, uriFile))
	}
	if cfg.Proxy != "" {
		ret = append(ret, bot.WithProxy(cfg.Proxy))
	}
	if cfg.NetworkFamily != "" {
		ret = append(ret, bot.WithNetworkFamily(cfg.NetworkFamily))
	}

	return
}

/*

################################################################################
## Конфигурация телеграм бота.
TelegramBot:
  ## UriApi URI-адрес и шаблон обращения к API-серверу телеграм.
  ## Используется при наличии локального сервера телеграм.
  ## Первый %s — место вставки токена доступа, второй %s — место вставки команды API.
  ## Пример: https://tg0.domain.tld/bot%s/%s
  ## Default value: "" — используется официальный API-сервер телеграм.
  UriApi: !!str ""
  ## UriFile URI-адрес и шаблон точки доступа для загрузки файлов.
  ## Первый %s — место вставки токена доступа, второй %s — место вставки пути и имени файла.
  ## Пример: https://tg0.domain.tld/file/bot%s/%s
  ## Default value: "" — используется официальный сервер загрузки файлов телеграм.
  UriFile: !!str ""
  ## LogoutFlagFile Файл-флаг выполнения команды LogOut для телеграм бота.
  ## Применяется при смене сервера телеграм с официального облака на выделенный сервер и обратно.
  ## После выполнения команды LogOut API становится недоступным на 10 минут, в течение которых
  ## очищается файловый кеш на серверах телеграм.
  ## Пример: /run/myservice/telegram-logout.file
  ## Default value: ""
  LogoutFlagFile: !!str ""
  ## Token Токен телеграм бота.
  ## Регистрация, настройка и выдача токена выполняются через бота @BotFather.
  ## Default value: ""
  Token: !!str ""
  ## Webhook URL-адрес для получения вызовов от серверов телеграм.
  ## Если не указан, используется режим опроса серверов телеграм по таймеру (long polling).
  ## Если указано "-", получение обновлений от серверов телеграм отключается.
  ## Default value: ""
  Webhook: !!str ""
  ## MiniAppUri Базовый URI-адрес размещения мини-приложений телеграм.
  ## Default value: "/miniapp"
  MiniAppUri: !!str "/miniapp"
  ## NetworkFamily Семейство протоколов, используемое для транспорта TCP/IP при подключении к api.telegram.org.
  ## Применяется при проблемах со связью на стороне телеграм (например, когда не работает IPv6).
  ## Доступные значения:
  ##   "tcp4" — только протокол IPv4;
  ##   "tcp6" — только протокол IPv6;
  ##   ""     — любой доступный протокол в соответствии с настройками операционной системы.
  ## Default value: ""
  NetworkFamily: !!str ""
  ## Proxy Прокси-сервер для подключения к API-серверу телеграм (http://, https:// или socks5://).
  ## Default value: ""
  Proxy: !!str ""


################################################################################
*/
