package types

import (
	"fmt"
	"strconv"
	"time"
)

// Time Время в формате Unix: целое число секунд от эпохи.
// JSON-сериализация — целое число, как в объектах Bot API.
type Time struct {
	time.Time
}

// MarshalJSON Сериализация времени в JSON как число секунд Unix.
//
//goland:noinspection GoMixedReceiverTypes
func (t Time) MarshalJSON() (ret []byte, err error) {
	ret = []byte(strconv.FormatInt(t.Unix(), 10))

	return
}

// UnmarshalJSON Десериализация времени из JSON-числа секунд Unix.
//
//goland:noinspection GoMixedReceiverTypes,GoErrorStringFormat
func (t *Time) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "не удалось разобрать время из %q: %v."

	var (
		sec int64
	)

	if sec, err = strconv.ParseInt(string(data), 10, 64); err != nil {
		err = fmt.Errorf(errTemplate, string(data), err)
		return
	}
	t.Time = time.Unix(sec, 0).UTC()

	return
}
