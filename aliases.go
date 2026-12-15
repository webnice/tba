// Package tba Алиасы опорных типов подпакетов библиотеки.
package tba

import (
	"github.com/webnice/tba/v11/bot"
	"github.com/webnice/tba/v11/types"
)

// Опорные типы пакета bot.
type (
	// Option Функция настройки клиента Bot API.
	Option = bot.Option
	// HTTPClient Интерфейс HTTP-клиента, совместим с *http.Client.
	HTTPClient = bot.HTTPClient
	// Logger Интерфейс логирования клиента.
	Logger = bot.Logger
	// SendLimiter Проактивный лимитер скорости отправки сообщений.
	SendLimiter = bot.SendLimiter
	// Error Ошибка вызова Bot API: код, описание и параметры ошибки Telegram.
	Error = bot.Error
)

// Опорные типы пакета types.
type (
	// ChatID Идентификатор чата: целое число или имя пользователя @username.
	ChatID = types.ChatID
	// Time Время в формате Unix.
	Time = types.Time
	// File Файл для отправки: путь, байты, поток, URL или file_id.
	File = types.File
)

// Request-структуры методов Bot API.
type (
	CopyMessageRequest             = bot.CopyMessageRequest
	CopyMessagesRequest            = bot.CopyMessagesRequest
	DeleteMessageRequest           = bot.DeleteMessageRequest
	DeleteMessagesRequest          = bot.DeleteMessagesRequest
	DeleteWebhookRequest           = bot.DeleteWebhookRequest
	EditMessageCaptionRequest      = bot.EditMessageCaptionRequest
	EditMessageLiveLocationRequest = bot.EditMessageLiveLocationRequest
	EditMessageReplyMarkupRequest  = bot.EditMessageReplyMarkupRequest
	EditMessageTextRequest         = bot.EditMessageTextRequest
	ForwardMessageRequest          = bot.ForwardMessageRequest
	ForwardMessagesRequest         = bot.ForwardMessagesRequest
	GetChatMemberRequest           = bot.GetChatMemberRequest
	GetChatRequest                 = bot.GetChatRequest
	GetFileRequest                 = bot.GetFileRequest
	GetUpdatesRequest              = bot.GetUpdatesRequest
	GetUserProfilePhotosRequest    = bot.GetUserProfilePhotosRequest
	LeaveChatRequest               = bot.LeaveChatRequest
	SendChatActionRequest          = bot.SendChatActionRequest
	SendContactRequest             = bot.SendContactRequest
	SendDiceRequest                = bot.SendDiceRequest
	SendLocationRequest            = bot.SendLocationRequest
	SendMessageRequest             = bot.SendMessageRequest
	SendPollRequest                = bot.SendPollRequest
	SendVenueRequest               = bot.SendVenueRequest
	SetMessageReactionRequest      = bot.SetMessageReactionRequest
	SetWebhookRequest              = bot.SetWebhookRequest
	StopMessageLiveLocationRequest = bot.StopMessageLiveLocationRequest
)

// Конструкторы опорных типов пакета bot.
var (
	// NewSendLimiter Создание лимитера отправки с заданными интервалами.
	NewSendLimiter = bot.NewSendLimiter
	// NewDefaultSendLimiter Лимитер со стандартными ограничениями Telegram.
	NewDefaultSendLimiter = bot.NewDefaultSendLimiter
)
