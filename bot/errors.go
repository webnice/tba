package bot

import (
	"fmt"

	"github.com/webnice/dic"
	"github.com/webnice/tba/v11/types"
)

// Шаблоны ошибок справочника пакета.
const (
	errConfigurationInvalid  = "некорректная конфигурация клиента: %s."
	errConfigurationConflict = "опции %q и %q несовместимы: полная замена HTTP-клиента исключает настройку транспорта прокси и семейства протоколов."
	errInvalidRequest        = "некорректный запрос метода %s: %s."
	errFloodWait             = "превышен лимит частоты запросов, повтор через %d сек."
	errChatMigrated          = "чат перенесён в супергруппу с идентификатором %d."
)

// Catalog Справочник ошибок пакета bot.
type Catalog struct {
	dic.Errors
	// ConfigurationInvalid Некорректное значение опции конфигурации.
	ConfigurationInvalid dic.IError
	// ConfigurationConflict Конфликт опций конфигурации.
	ConfigurationConflict dic.IError
	// InvalidRequest Некорректные данные запроса метода API.
	InvalidRequest dic.IError
	// FloodWait Превышен лимит частоты запросов.
	FloodWait dic.IError
	// ChatMigrated Чат перенесён в супергруппу.
	ChatMigrated dic.IError
}

// catalog Справочник ошибок пакета bot.
var catalog = &Catalog{
	Errors:                dic.Error(),
	ConfigurationInvalid:  dic.NewError(errConfigurationInvalid, "описание"),
	ConfigurationConflict: dic.NewError(errConfigurationConflict, "первая опция", "вторая опция"),
	InvalidRequest:        dic.NewError(errInvalidRequest, "метод", "ошибка"),
	FloodWait:             dic.NewError(errFloodWait, "секунды"),
	ChatMigrated:          dic.NewError(errChatMigrated, "идентификатор"),
}

// Errors Справочник ошибок пакета bot; сравнение ошибок вызова — через
// errors.Is(err, bot.Errors().FloodWait.Anchor()).
func Errors() *Catalog { return catalog }

// Error Ошибка вызова Bot API: код, описание и параметры ошибки Telegram.
type Error struct {
	// Code Код ошибки Telegram.
	Code int64
	// Description Описание ошибки.
	Description string
	// Parameters Дополнительные параметры ошибки.
	Parameters types.ResponseParameters
}

// Error Реализация интерфейса error.
func (e *Error) Error() (ret string) {
	const tplMigrate = "чат перенесён в супергруппу с идентификатором %d: %s."

	switch {
	case e.Parameters.MigrateToChatID != 0:
		ret = fmt.Sprintf(tplMigrate, e.Parameters.MigrateToChatID, e.Description)
	default:
		ret = e.Description
	}

	return
}

// Is Сравнение ошибки с якорями справочника ошибок dic.
func (e *Error) Is(target error) (ret bool) {
	switch target {
	case catalog.FloodWait.Anchor():
		ret = e.Code == statusTooManyRequests
	case catalog.ChatMigrated.Anchor():
		ret = e.Parameters.MigrateToChatID != 0
	}

	return
}
