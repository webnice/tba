package handlers

import (
	"github.com/webnice/dic"
)

// Шаблоны ошибок справочника пакета.
const (
	errRuntime       = "Вызов %s вне процесса Run клиента: выполняйте вызов внутри функции процесса Run."
	errNotAuthorized = "Клиент не авторизован: выполните авторизацию внутри процесса Run."
)

// Catalog Справочник ошибок пакета handlers.
type Catalog struct {
	dic.Errors
	// Runtime Вызов вне процесса Run клиента.
	Runtime dic.IError
	// NotAuthorized Клиент не авторизован.
	NotAuthorized dic.IError
}

// catalog Справочник ошибок пакета handlers.
var catalog = &Catalog{
	Errors:        dic.Error(),
	Runtime:       dic.NewError(errRuntime, "вызов"),
	NotAuthorized: dic.NewError(errNotAuthorized),
}

// Errors Справочник ошибок пакета handlers; сравнение ошибок вызова — через
// errors.Is(err, handlers.Errors().Runtime.Anchor()).
func Errors() *Catalog { return catalog }
