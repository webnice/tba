package cfgbot

import "github.com/webnice/dic"

// Константы ошибок.
const (
	cConfigNil           = "Конфигурация телеграм бота не может быть nil."
	cPanic               = "Перехвачена паника:\n%v\n%s."
	cGetWebhookInfo      = "Загрузка информации о вебхуке телеграм бота прервана ошибкой: %s."
	cWebhookCreate       = "Создание URI для получения webhook прервано ошибкой: %s."
	cWebhookRegistration = "Регистрация URI webhook %q прервано ошибкой: %s."
)

// Error Структура справочника ошибок.
type Error struct {
	dic.Errors

	// ConfigNil Конфигурация телеграм бота не может быть nil.
	ConfigNil dic.IError

	// Panic Перехвачена паника: ... ...
	Panic dic.IError

	// GetWebhookInfo Загрузка информации о вебхуке телеграм бота прервана ошибкой: ...
	GetWebhookInfo dic.IError

	// WebhookCreate Создание URI для получения webhook прервано ошибкой: ...
	WebhookCreate dic.IError

	// WebhookRegistration Регистрация URI webhook ... прервано ошибкой: ...
	WebhookRegistration dic.IError
}

// Справочник ошибок пакета.
var errSingleton = &Error{
	Errors:              dic.Error(),
	ConfigNil:           dic.NewError(cConfigNil),
	Panic:               dic.NewError(cPanic, "ошибка", "стек вызова"),
	GetWebhookInfo:      dic.NewError(cGetWebhookInfo, "ошибка"),
	WebhookCreate:       dic.NewError(cWebhookCreate, "ошибка"),
	WebhookRegistration: dic.NewError(cWebhookRegistration, "адрес", "ошибка"),
}

// Errors Справочник ошибок пакета.
func Errors() *Error { return errSingleton }
