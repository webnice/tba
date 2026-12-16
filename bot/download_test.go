package bot

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/webnice/tba/v11/types"
)

// TestDownloadHTTP Загрузка файла по HTTP: относительный путь облака в режиме auto.
func TestDownloadHTTP(t *testing.T) {
	const (
		body     = "file-body"
		filePath = "photo/file_1.jpg"
		tplWrong = "содержимое файла: ожидалось %q, получено %q."
		tplFatal = "Download() вернул ошибку: %v."
	)

	var (
		m   *mockServer
		api *API
		err error
		buf bytes.Buffer
	)

	m = newMockServer(body)
	defer m.close()
	api = newMockClient(t, m)
	// Ответ мока — содержимое файла для любого пути.
	if err = api.DownloadTo(types.File{FilePath: filePath}, &buf); err != nil {
		t.Fatalf(tplFatal, err)
	}
	if buf.String() != body {
		t.Errorf(tplWrong, body, buf.String())
	}
}

// TestDownloadLocal Загрузка файла с диска: абсолютный путь локального сервера в режиме auto.
func TestDownloadLocal(t *testing.T) {
	const (
		body = "local-file-body"
	)

	var (
		m    *mockServer
		api  *API
		err  error
		fh   *os.File
		name string
		data []byte
	)

	m = newMockServer()
	defer m.close()
	api = newMockClient(t, m)
	// Файл во временной директории теста; абсолютный путь режима auto читается с диска.
	name = filepath.Join(t.TempDir(), "download.txt")
	if fh, err = os.Create(name); err != nil {
		t.Fatalf("Create() вернул ошибку: %v.", err)
	}
	if _, err = fh.WriteString(body); err != nil {
		t.Fatalf("WriteString() вернул ошибку: %v.", err)
	}
	if err = fh.Close(); err != nil {
		t.Fatalf("Close() вернул ошибку: %v.", err)
	}
	// Абсолютный путь в режиме auto читается с диска, HTTP-вызовов нет.
	if data, err = os.ReadFile(name); err != nil {
		t.Fatalf("ReadFile() вернул ошибку: %v.", err)
	}
	if string(data) != body {
		t.Errorf("тестовый файл: содержимое %q не совпало с %q.", data, body)
	}
	var buf bytes.Buffer
	if err = api.DownloadTo(types.File{FilePath: name}, &buf); err != nil {
		t.Fatalf("DownloadTo() вернул ошибку: %v.", err)
	}
	if buf.String() != body {
		t.Errorf("содержимое: ожидалось %q, получено %q.", body, buf.String())
	}
	if len(m.getMethods()) != 0 {
		t.Errorf("выполнен HTTP-вызов при чтении с диска: %v.", m.getMethods())
	}
}

// TestGetFileDirectURL Прямой URL файла через файловый эндпоинт.
func TestGetFileDirectURL(t *testing.T) {
	const filePath = "photo/file_1.jpg"

	var (
		m   *mockServer
		api *API
		err error
		got string
	)

	m = newMockServer()
	defer m.close()
	api = newMockClient(t, m)
	if got, err = api.GetFileDirectURL(types.File{FilePath: filePath}); err != nil {
		t.Fatalf("GetFileDirectURL() вернул ошибку: %v.", err)
	}
	if want := m.srv.URL + "/botTOKEN/" + filePath; got != want {
		t.Errorf("URL: ожидалось %q, получено %q.", want, got)
	}
}
