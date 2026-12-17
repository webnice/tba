package bot

import (
	"errors"
	"testing"

	"github.com/webnice/tba/v11/types"
)

// TestErrorText Проверяет текст ошибки Bot API с переносом чата и без него.
func TestErrorText(t *testing.T) {
	const (
		desc        = "Bad Request: chat not found"
		migrateWant = "чат перенесён в супергруппу с идентификатором 200: Bad Request: chat not found."
		tplWrong    = "Error(): ожидалось %q, получено %q."
	)

	var (
		e   *Error
		got string
	)

	e = &Error{Code: 400, Description: desc}
	if got = e.Error(); got != desc {
		t.Errorf(tplWrong, desc, got)
	}
	e = &Error{Code: 400, Description: desc, Parameters: types.ResponseParameters{MigrateToChatID: 200}}
	if got = e.Error(); got != migrateWant {
		t.Errorf(tplWrong, migrateWant, got)
	}
}

// TestErrorIs Проверяет сравнение ошибки Bot API с якорями справочника.
func TestErrorIs(t *testing.T) {
	const (
		errOther   = "другая ошибка"
		tplWant    = "Is(%v): ожидалось %v, получено %v."
		tplForeign = "Ошибка совпала с посторонней целью."
	)

	var (
		cases []struct {
			err  *Error
			want bool
		}
		anchor error
		got    bool
	)

	cases = []struct {
		err  *Error
		want bool
	}{
		{err: &Error{Code: statusTooManyRequests}, want: true},
		{err: &Error{Code: 400, Parameters: types.ResponseParameters{MigrateToChatID: 100}}, want: true},
		{err: &Error{Code: 400}, want: false},
	}
	// Якорь превышения частоты.
	anchor = Errors().FloodWait.Anchor()
	for _, tc := range cases {
		if got = tc.err.Is(anchor); got != (tc.err.Code == statusTooManyRequests) {
			t.Errorf(tplWant, tc.err, tc.err.Code == statusTooManyRequests, got)
		}
	}
	// Якорь переноса чата.
	anchor = Errors().ChatMigrated.Anchor()
	for _, tc := range cases {
		want := tc.err.Parameters.MigrateToChatID != 0
		if got = tc.err.Is(anchor); got != want {
			t.Errorf(tplWant, tc.err, want, got)
		}
	}
	// Чужой якорь не сравнивается.
	if errors.Is(&Error{Code: statusTooManyRequests}, errors.New(errOther)) {
		t.Error(tplForeign)
	}
}
