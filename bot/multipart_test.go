package bot

import (
	"strings"
	"testing"

	"github.com/webnice/tba/v11/types"
)

// TestSendPhotoMultipart Отправка фото содержимым: multipart-сборка запроса.
func TestSendPhotoMultipart(t *testing.T) {
	const (
		answer     = `{"ok":true,"result":{"message_id":7,"date":1700000000,"chat":{"id":100,"type":"private"}}}`
		fileBody   = "PNG-data"
		tplWrongCT = "Content-Type не multipart: %q."
		tplWrong   = "часть %q: ожидалось %q, получено %q."
	)

	var (
		m       *mockServer
		api     *API
		err     error
		cid     = types.ChatID{ID: 100}
		caption = "фото"
	)

	m = newMockServer(answer)
	defer m.close()
	api = newMockClient(t, m)
	_, err = api.SendPhoto(SendPhotoRequest{ChatID: &cid, Photo: types.FileFromBytes([]byte(fileBody)), Caption: &caption})
	if err != nil {
		t.Fatalf("SendPhoto() вернул ошибку: %v.", err)
	}
	// Проверка multipart-запроса.
	if len(m.getContentTypes()) == 0 || !strings.HasPrefix(m.getContentTypes()[0], "multipart/form-data") {
		t.Fatalf(tplWrongCT, m.getContentTypes())
	}
	if got := m.getParts()[0]["chat_id"]; got != "100" {
		t.Errorf(tplWrong, "chat_id", "100", got)
	}
	if got := m.getParts()[0]["caption"]; got != caption {
		t.Errorf(tplWrong, "caption", caption, got)
	}
	if got := m.getParts()[0]["photo"]; got != "attach://photo" {
		t.Errorf(tplWrong, "photo", "attach://photo", got)
	}
	if got := string(m.getFiles()[0]["photo"]); got != fileBody {
		t.Errorf(tplWrong, "photo(содержимое)", fileBody, got)
	}
}

// TestSendPhotoFileID Отправка фото идентификатором: обычная форма без multipart.
func TestSendPhotoFileID(t *testing.T) {
	const answer = `{"ok":true,"result":{"message_id":7,"date":1700000000,"chat":{"id":100,"type":"private"}}}`

	var (
		m   *mockServer
		api *API
		err error
		cid = types.ChatID{ID: 100}
	)

	m = newMockServer(answer)
	defer m.close()
	api = newMockClient(t, m)
	_, err = api.SendPhoto(SendPhotoRequest{ChatID: &cid, Photo: types.FileID("AgADAgADqacxG6sM")})
	if err != nil {
		t.Fatalf("SendPhoto() вернул ошибку: %v.", err)
	}
	if len(m.getContentTypes()) != 0 {
		t.Fatalf("multipart не ожидался, Content-Type: %q.", m.getContentTypes()[0])
	}
	if got := m.getRequests()[0].Get("photo"); got != "AgADAgADqacxG6sM" {
		t.Errorf("параметр photo: получено %q.", got)
	}
}

// TestSendMediaGroupAttach Медиагруппа: файлы внутри объектов — ссылки attach://.
func TestSendMediaGroupAttach(t *testing.T) {
	const (
		answer   = `{"ok":true,"result":[{"message_id":8,"date":1700000000,"chat":{"id":100,"type":"private"}}]}`
		tplWrong = "часть %q: ожидалось %q, получено %q."
	)

	var (
		m   *mockServer
		api *API
		err error
		cid = types.ChatID{ID: 100}
	)

	m = newMockServer(answer)
	defer m.close()
	api = newMockClient(t, m)
	_, err = api.SendMediaGroup(SendMediaGroupRequest{
		ChatID: cid,
		Media: []types.InputMedia{
			&types.InputMediaPhoto{Type: "photo", Media: types.FileFromBytes([]byte("jpg-data"))},
			&types.InputMediaPhoto{Type: "photo", Media: types.FileID("AgADAgADqacxG6sM")},
		},
	})
	if err != nil {
		t.Fatalf("SendMediaGroup() вернул ошибку: %v.", err)
	}
	// Параметр media содержит JSON со ссылкой attach:// и file_id.
	media := m.getParts()[0]["media"]
	if !strings.Contains(media, `"attach://file0"`) {
		t.Errorf(tplWrong, "media", "attach://file0", media)
	}
	if !strings.Contains(media, `"AgADAgADqacxG6sM"`) {
		t.Errorf(tplWrong, "media", "file_id", media)
	}
	if got := string(m.getFiles()[0]["file0"]); got != "jpg-data" {
		t.Errorf(tplWrong, "file0(содержимое)", "jpg-data", got)
	}
}
