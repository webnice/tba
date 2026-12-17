package types_test

import (
	"encoding/json"
	"testing"

	"github.com/webnice/tba/v11/types"
)

// TestChatIDJSON Проверяет сериализацию и десериализацию идентификатора чата.
func TestChatIDJSON(t *testing.T) {
	const (
		tplWrong    = "ChatID: ожидалось %q, получено %q."
		tplFatalDec = "UnmarshalJSON(%s) вернул ошибку: %v."
		tplWantErr  = "UnmarshalJSON(%s) не вернул ошибку."
	)

	var (
		cid  types.ChatID
		data []byte
		err  error
	)

	// Числовой идентификатор.
	cid = types.ChatID{ID: -100123}
	if data, err = json.Marshal(cid); err != nil {
		t.Fatalf(tplFatalDec, "marshal id", err)
	}
	if string(data) != "-100123" {
		t.Errorf(tplWrong, "-100123", string(data))
	}
	if err = json.Unmarshal([]byte("-100123"), &cid); err != nil || cid.ID != -100123 || cid.Username != "" {
		t.Fatalf(tplFatalDec, "-100123", err)
	}
	// Имя пользователя при сериализации и разборе.
	cid = types.ChatID{Username: "channel"}
	if data, err = json.Marshal(cid); err != nil {
		t.Fatalf(tplFatalDec, "marshal username", err)
	}
	if string(data) != `"@channel"` {
		t.Errorf(tplWrong, `"@channel"`, string(data))
	}
	for _, tc := range []struct {
		in   string
		want string
	}{
		{`"@channel"`, "channel"},
		{`"plain"`, "plain"},
	} {
		if err = json.Unmarshal([]byte(tc.in), &cid); err != nil {
			t.Fatalf(tplFatalDec, tc.in, err)
		}
		if cid.Username != tc.want || cid.ID != 0 {
			t.Errorf(tplWrong, tc.want, cid.Username)
		}
	}
	if err = json.Unmarshal([]byte(`{bad`), &cid); err == nil {
		t.Errorf(tplWantErr, "bad json")
	}
}
