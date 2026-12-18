package cfgbot

import (
	"context"
	"sync"

	"github.com/webnice/tba/v11/bot"
	"github.com/webnice/tba/v11/handlers"
	"github.com/webnice/tba/v11/types"
)

const (
	// Размер буфера канала входящих обновлений.
	inputChannelBufferSize = 500

	// Тайм-аут в секундах длительного опроса сервера телеграм для получения обновлений.
	getUpdatesRequestTimeout = 60

	// Шаблон адреса точки доступа для загрузки файлов телеграм по умолчанию.
	defaultEndpointFile = "https://api.telegram.org/file/bot%s/%s"
)

// Interface Интерфейс пакета.
type Interface interface {
	// Use Подключение общих промежуточных обработчиков событий.
	Use(middlewares ...handlers.MiddlewareFunc)

	// API Доступ к объекту клиента Bot API.
	API() *bot.API

	// Handlers Доступ к диспетчеру событий телеграм бота.
	Handlers() *handlers.Handlers

	// BotUser Информация о боте, полученная при авторизации.
	BotUser() types.BotFullInfo

	// Start Инициализация и запуск фоновых потоков телеграм бота.
	Start(ctx context.Context, cfg *Configuration) (err error)

	// LogOut Выполнение процедуры завершения работы телеграм бота и обработки флага выхода с сервера.
	LogOut() (err error)

	// IsReady Флаг готовности телеграм бота к работе.
	IsReady() bool

	// Process Передача внешне принятого обновления в обработку.
	Process(update *types.Update)

	// ProcessContext Передача внешне принятого обновления в обработку с контекстом.
	ProcessContext(ctx context.Context, update *types.Update)

	// RecoveryMiddleware Промежуточный обработчик перехвата паник со стеком вызовов.
	RecoveryMiddleware() handlers.MiddlewareFunc

	// Errors Справочник ошибок пакета.
	Errors() *Error

	// Printf Реализация интерфейса bot.Logger.
	Printf(format string, args ...any)
}

// Option Функция настройки объекта пакета.
type Option func(b *impl)

// Объект сущности пакета.
type impl struct {
	log         Logger                     // Журнал событий жизненного цикла.
	httpClient  bot.HTTPClient             // Пользовательский HTTP-клиент; nil — создание по настройкам конфигурации.
	setup       []func(*handlers.Handlers) // Функции настройки диспетчера перед запуском приёма обновлений.
	mux         sync.RWMutex               // Защита состояния бота.
	api         *bot.API                   // Клиент Bot API.
	hnd         *handlers.Handlers         // Диспетчер событий Bot API.
	msgInp      chan *types.Update         // Канал входящих сообщений телеграм бота.
	botCfg      *Configuration             // Конфигурация телеграм бота.
	botUser     types.BotFullInfo          // Объект пользователя телеграм бота.
	botReady    bool                       // Флаг готовности телеграм бота к работе.
	middlewares []handlers.MiddlewareFunc  // Общие промежуточные обработчики событий.
}

// Разрешённые по умолчанию обновления, передаваемые сервером телеграм боту.
func defaultAllowedUpdates() (ret []string) {
	return []string{
		"message",
		"edited_message",
		"channel_post",
		"edited_channel_post",
		"business_connection",
		"business_message",
		"edited_business_message",
		"deleted_business_messages",
		"message_reaction",
		"message_reaction_count",
		"inline_query",
		"chosen_inline_result",
		"callback_query",
		"shipping_query",
		"pre_checkout_query",
		"purchased_paid_media",
		"poll",
		"poll_answer",
		"my_chat_member",
		"chat_member",
		"chat_join_request",
		"chat_boost",
		"removed_chat_boost",
		"managed_bot",
	}
}
