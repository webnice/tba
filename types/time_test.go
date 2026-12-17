package types_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/webnice/tba/v11/types"
)

// TestTimeJSON Проверяет сериализацию и десериализацию времени Unix.
func TestTimeJSON(t *testing.T) {
	const (
		sec         = int64(1700000000)
		tplWrong    = "Time: ожидалось %q, получено %q."
		tplFatalDec = "UnmarshalJSON() вернул ошибку: %v."
		tplWantErr  = "UnmarshalJSON() не вернул ошибку."
	)

	var (
		tm   types.Time
		data []byte
		err  error
	)

	tm = types.Time{Time: time.Unix(sec, 0).UTC()}
	if data, err = json.Marshal(tm); err != nil {
		t.Fatalf(tplFatalDec, err)
	}
	if string(data) != "1700000000" {
		t.Errorf(tplWrong, "1700000000", string(data))
	}
	if err = json.Unmarshal([]byte("1700000000"), &tm); err != nil {
		t.Fatalf(tplFatalDec, err)
	}
	if tm.Unix() != sec {
		t.Errorf("Unix(): ожидалось %d, получено %d.", sec, tm.Unix())
	}
	if err = json.Unmarshal([]byte(`"not-a-time"`), &tm); err == nil {
		t.Error(tplWantErr)
	}
}
