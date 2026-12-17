package bot

import (
	"fmt"

	"github.com/webnice/dic"
	"github.com/webnice/tba/v11/types"
)

// Шаблоны ошибок справочника пакета.
const (
	errConfigurationInvalid  = "Некорректная конфигурация клиента: %s."
	errConfigurationConflict = "Опции %q и %q несовместимы: полная замена HTTP-клиента исключает настройку транспорта прокси и семейства протоколов."
	errInvalidRequest        = "Некорректный запрос метода %s: %s."
	errDecode                = "Ошибка разбора ответа метода %s: %s."
	errFloodWait             = "Превышен лимит частоты запросов, повтор через %d сек."
	errChatMigrated          = "Чат перенесён в супергруппу с идентификатором %d."
)

// Catalog Справочник ошибок пакета bot.
type Catalog struct {
	dic.Errors
	// ConfigurationInvalid Некорректная конфигурация клиента: ...
	ConfigurationInvalid dic.IError
	// ConfigurationConflict Опции ... и ... несовместимы: полная замена HTTP-клиента исключает настройку транспорта прокси и семейства протоколов.
	ConfigurationConflict dic.IError
	// InvalidRequest Некорректный запрос метода ...: ...
	InvalidRequest dic.IError
	// Decode Ошибка разбора ответа метода ...: ...
	Decode dic.IError
	// FloodWait Превышен лимит частоты запросов, повтор через ... сек.
	FloodWait dic.IError
	// ChatMigrated Чат перенесён в супергруппу с идентификатором ...
	ChatMigrated dic.IError
}

// Справочник ошибок пакета bot.
var catalog = &Catalog{
	Errors:                dic.Error(),
	ConfigurationInvalid:  dic.NewError(errConfigurationInvalid, "описание"),
	ConfigurationConflict: dic.NewError(errConfigurationConflict, "первая опция", "вторая опция"),
	InvalidRequest:        dic.NewError(errInvalidRequest, "метод", "ошибка"),
	Decode:                dic.NewError(errDecode, "метод", "ошибка"),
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
