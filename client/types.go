package client

import (
	"context"
	"net/url"
	"sync"

	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/dcs"
	"go.uber.org/zap"
)

// Константы пакета.
const (
	// GotdVersion Версия зависимости gotd/td, на которую ориентирован пакет.
	GotdVersion = "v0.180.0"
	// Принудительное использование стека IPv4.
	networkFamilyTCP4 = "tcp4"
	// Принудительное использование стека IPv6.
	networkFamilyTCP6 = "tcp6"
)

// Option Функция настройки клиента.
type Option func(*API) error

// API Клиент Client API Telegram поверх зависимости gotd/td: чистый
// конструктор без сетевых вызовов, единый стиль опций с пакетом bot.
type API struct {
	// Идентификатор приложения Telegram.
	appID int
	// Хеш приложения Telegram.
	appHash string
	// ctx Контекст handle; nil — контекст отсутствует.
	ctx context.Context
	// session Хранилище сессии; nil — сессия только в памяти.
	session telegram.SessionStorage
	// proxy Адрес прокси для подключения.
	proxy *url.URL
	// family Принудительное семейство стека протоколов.
	family string
	// mtproxy Резолвер MTProto-прокси.
	mtproxy dcs.Resolver
	// mtpAddr Адрес MTProto-прокси для передачи в initConnection.
	mtpAddr string
	// device Профиль устройства для запросов API; пустой — профиль
	// официального клиента Telegram Desktop.
	device telegram.DeviceConfig
	// resolver Заданный вручную резолвер подключения; исключает proxy/family.
	resolver dcs.Resolver
	// resolverCustom Признак заданного вручную резолвера.
	resolverCustom bool
	// logger Структурированный логгер; nil — логирование выключено.
	logger *zap.Logger
	// middlewares Обёртки invoker gotd (метрики и прочее).
	middlewares []telegram.Middleware
	// raw Дополнительная настройка параметров gotd; escape hatch.
	raw func(*telegram.Options)
	// run Состояние процесса Run; указатель общий для handle WithContext.
	run *runState
}

// Состояние текущего процесса Run.
type runState struct {
	// mux Защита current и updateHandler при конкурентном использовании.
	mux sync.RWMutex
	// current Текущий gotd-клиент процесса Run; nil вне Run.
	current *telegram.Client
	// updateHandler Обработчик входящих обновлений MTProto; nil — не зарегистрирован.
	updateHandler telegram.UpdateHandler
}
