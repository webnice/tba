package bot

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

// HTTPClient Интерфейс HTTP-клиента, совместим с *http.Client.
type HTTPClient interface {
	Do(req *http.Request) (resp *http.Response, err error)
}

// Logger Интерфейс логирования клиента, совместим с log.Logger.
type Logger interface {
	Printf(format string, args ...any)
}

// Option Функция настройки клиента Bot API; ошибка опции прерывает создание клиента.
type Option func(api *API) (err error)

// API Клиент Bot API. Безопасен для конкурентного использования.
type API struct {
	// Токен бота.
	token string
	// Шаблон адреса методов API.
	endpointAPI string
	// Шаблон адреса файлов API.
	endpointFile string
	// HTTP-клиент выполнения запросов.
	client HTTPClient
	// Контекст вызовов; nil — контекста нет, действуют транспортные тайм-ауты.
	ctx context.Context
	// Ожидание и повтор запроса при превышении лимита частоты.
	floodRetry bool
	// Режим загрузки файлов с сервера.
	fileMode FileMode
	// Проактивный лимитер скорости отправки; nil — лимитер выключен.
	limiter *SendLimiter
	// Повторы сетевых ошибок; nil — повторы выключены.
	retry *retryConfiguration
	// Логгер; nil — логирование выключено.
	logger Logger
	// Настройки транспорта по умолчанию.
	proxy  *url.URL
	family string
	// Признак полной замены HTTP-клиента опцией.
	customClient bool
}

// Конфигурация повторов сетевых ошибок.
type retryConfiguration struct {
	// Число попыток повтора.
	attempts int
	// Базовая задержка первого повтора.
	base time.Duration
}
