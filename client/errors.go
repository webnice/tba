package client

import (
	"github.com/webnice/dic"
)

// Шаблоны ошибок справочника пакета.
const (
	errConfigurationInvalid  = "Некорректная конфигурация клиента: %s."
	errConfigurationConflict = "Опции %q и %q несовместимы: заданные вручную сетевые настройки исключают настройку транспорта прокси и семейства протоколов."
	errRuntime               = "Вызов %s вне процесса Run: выполняйте вызов внутри функции процесса Run."
)

// Catalog Справочник ошибок пакета client.
type Catalog struct {
	dic.Errors
	// ConfigurationInvalid Некорректное значение опции конфигурации.
	ConfigurationInvalid dic.IError
	// ConfigurationConflict Конфликт опций конфигурации.
	ConfigurationConflict dic.IError
	// Runtime Вызов вне процесса Run.
	Runtime dic.IError
}

// Справочник ошибок пакета client.
var catalog = &Catalog{
	Errors:                dic.Error(),
	ConfigurationInvalid:  dic.NewError(errConfigurationInvalid, "описание"),
	ConfigurationConflict: dic.NewError(errConfigurationConflict, "первая опция", "вторая опция"),
	Runtime:               dic.NewError(errRuntime, "вызов"),
}

// Errors Справочник ошибок пакета client; сравнение ошибок вызова — через
// errors.Is(err, client.Errors().ConfigurationInvalid.Anchor()).
func Errors() *Catalog { return catalog }
