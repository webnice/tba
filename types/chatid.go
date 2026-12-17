package types

import (
	"encoding/json"
	"strconv"
	"strings"
)

// ChatID Идентификатор чата: целое число или имя пользователя/канала.
// JSON-представление — число либо строка в формате @username.
type ChatID struct {
	// ID Числовой идентификатор чата.
	ID int64
	// Username Имя пользователя или канала без символа @.
	Username string
}

// String Строковое представление идентификатора чата.
//
//goland:noinspection GoMixedReceiverTypes
func (cid ChatID) String() (ret string) {
	if cid.Username != "" {
		ret = "@" + cid.Username
		return
	}
	ret = strconv.FormatInt(cid.ID, 10)

	return
}

// MarshalJSON Сериализация идентификатора чата: число или строка @username.
//
//goland:noinspection GoMixedReceiverTypes
func (cid ChatID) MarshalJSON() (ret []byte, err error) {
	if cid.Username != "" {
		ret, err = json.Marshal("@" + cid.Username)
		return
	}
	ret, err = json.Marshal(cid.ID)

	return
}

// UnmarshalJSON Десериализация идентификатора чата из числа или строки.
//
//goland:noinspection GoMixedReceiverTypes
func (cid *ChatID) UnmarshalJSON(data []byte) (err error) {
	var (
		num  int64
		name string
	)

	if num, err = strconv.ParseInt(string(data), 10, 64); err == nil {
		cid.ID, cid.Username = num, ""
		return
	}
	if err = json.Unmarshal(data, &name); err != nil {
		return
	}
	name, _ = strings.CutPrefix(name, "@")
	cid.ID, cid.Username = 0, name

	return
}
