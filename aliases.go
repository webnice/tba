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
	// FileMode Режим загрузки файлов с сервера Telegram.
	FileMode = bot.FileMode
)

// Режимы загрузки файлов с сервера Telegram.
//
//goland:noinspection ALL
const (
	// FileModeAuto Автоматический выбор источника файла.
	FileModeAuto = bot.FileModeAuto
	// FileModeHTTP Загрузка файлов всегда по HTTP.
	FileModeHTTP = bot.FileModeHTTP
	// FileModeLocal Загрузка файлов всегда с диска собственного сервера.
	FileModeLocal = bot.FileModeLocal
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
	EditMessageMediaRequest        = bot.EditMessageMediaRequest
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
	SendAnimationRequest           = bot.SendAnimationRequest
	SendAudioRequest               = bot.SendAudioRequest
	SendChatActionRequest          = bot.SendChatActionRequest
	SendContactRequest             = bot.SendContactRequest
	SendDiceRequest                = bot.SendDiceRequest
	SendDocumentRequest            = bot.SendDocumentRequest
	SendLivePhotoRequest           = bot.SendLivePhotoRequest
	SendLocationRequest            = bot.SendLocationRequest
	SendMediaGroupRequest          = bot.SendMediaGroupRequest
	SendMessageRequest             = bot.SendMessageRequest
	SendPaidMediaRequest           = bot.SendPaidMediaRequest
	SendPhotoRequest               = bot.SendPhotoRequest
	SendPollRequest                = bot.SendPollRequest
	SendStickerRequest             = bot.SendStickerRequest
	SendVenueRequest               = bot.SendVenueRequest
	SendVideoNoteRequest           = bot.SendVideoNoteRequest
	SendVideoRequest               = bot.SendVideoRequest
	SendVoiceRequest               = bot.SendVoiceRequest
	SetMessageReactionRequest      = bot.SetMessageReactionRequest
	SetWebhookRequest              = bot.SetWebhookRequest
	StopMessageLiveLocationRequest = bot.StopMessageLiveLocationRequest
	UploadStickerFileRequest       = bot.UploadStickerFileRequest
)

// Конструкторы опорных типов пакета bot.
//
//goland:noinspection ALL
var (
	// NewSendLimiter Создание лимитера отправки с заданными интервалами.
	NewSendLimiter = bot.NewSendLimiter
	// NewDefaultSendLimiter Лимитер со стандартными ограничениями Telegram.
	NewDefaultSendLimiter = bot.NewDefaultSendLimiter
)
