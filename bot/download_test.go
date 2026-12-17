package bot

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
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

// Тип для тестирования ошибок записи.
type errWriter struct {
	err error
}

// Write Реализация io.Writer, всегда возвращающая ошибку.
func (w errWriter) Write(p []byte) (int, error) {
	return 0, w.err
}

// HTTP-клиент, всегда возвращающий сетевую ошибку.
type failHTTPClient struct {
	err error
}

// Do Реализация интерфейса HTTPClient.
func (c failHTTPClient) Do(req *http.Request) (*http.Response, error) {
	return nil, c.err
}

// TestWithFileMode Проверяет принудительные режимы загрузки файлов.
func TestWithFileMode(t *testing.T) {
	const (
		fileName    = "relative.txt"
		body        = "mode-body"
		httpBody    = "http-body"
		tplFatalNew = "New() вернул ошибку: %v."
		tplFatalDl  = "Download() вернул ошибку: %v."
		tplWrong    = "Содержимое: ожидалось %q, получено %q."
		tplHTTPCall = "Ожидался HTTP-вызов при FileModeHTTP."
	)

	var (
		m       *mockServer
		api     *API
		rc      io.ReadCloser
		data    []byte
		absPath string
		err     error
	)

	absPath = filepath.Join(t.TempDir(), "abs.txt")
	if err = os.WriteFile(absPath, []byte(body), 0o600); err != nil {
		t.Fatalf("Запись абсолютного файла: %v.", err)
	}
	m = newMockServer(httpBody)
	defer m.close()
	// Относительный путь в режиме Local читается с диска.
	t.Chdir(t.TempDir())
	if err = os.WriteFile(fileName, []byte(body), 0o600); err != nil {
		t.Fatalf("Запись относительного файла: %v.", err)
	}
	if api, err = New("TOKEN", WithEndpoint(m.endpoint(), m.endpoint()), WithFileMode(FileModeLocal)); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	if rc, err = api.Download(types.File{FilePath: fileName}); err != nil {
		t.Fatalf(tplFatalDl, err)
	}
	if data, err = io.ReadAll(rc); err != nil {
		t.Fatalf("Чтение: %v.", err)
	}
	_ = rc.Close()
	if string(data) != body {
		t.Errorf(tplWrong, body, string(data))
	}
	// Абсолютный путь в режиме HTTP загружается по HTTP.
	if api, err = New("TOKEN", WithEndpoint(m.endpoint(), m.endpoint()), WithFileMode(FileModeHTTP)); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	if rc, err = api.Download(types.File{FilePath: absPath}); err != nil {
		t.Fatalf(tplFatalDl, err)
	}
	if data, err = io.ReadAll(rc); err != nil {
		t.Fatalf("Чтение HTTP: %v.", err)
	}
	_ = rc.Close()
	if string(data) != httpBody {
		t.Errorf(tplWrong, httpBody, string(data))
	}
	if len(m.getMethods()) == 0 {
		t.Error(tplHTTPCall)
	}
}

// TestDownloadVariants Проверяет источники файлов и ошибки их разрешения.
func TestDownloadVariants(t *testing.T) {
	const (
		body          = "downloaded"
		fileID        = "file-1"
		tplFatalNew   = "New() вернул ошибку: %v."
		tplFatalDl    = "Download() вернул ошибку: %v."
		tplWantErr    = "Download(%+v) не вернул ожидаемую ошибку."
		tplWrong      = "Содержимое: ожидалось %q, получено %q."
		answerResolve = `{"ok":true,"result":{"file_id":"file-1","file_unique_id":"u1","file_path":"photos/f.jpg"}}`
		answerNoPath  = `{"ok":true,"result":{"file_id":"file-1","file_unique_id":"u1"}}`
		answerErr     = `{"ok":false,"error_code":400,"description":"bad file"}`
	)

	var (
		srv     *httptest.Server
		m       *mockServer
		api     *API
		rc      io.ReadCloser
		data    []byte
		missing string
		err     error
	)

	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()
	// Прямой URL загружается напрямую.
	if api, err = New("TOKEN", WithEndpoint(srv.URL+"/bot%s/%s", srv.URL+"/file/bot%s/%s")); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	if rc, err = api.Download(types.FileURL(srv.URL + "/direct.jpg")); err != nil {
		t.Fatalf(tplFatalDl, err)
	}
	if data, err = io.ReadAll(rc); err != nil {
		t.Fatalf("Чтение URL: %v.", err)
	}
	_ = rc.Close()
	if string(data) != body {
		t.Errorf(tplWrong, body, string(data))
	}
	// Разрешение file_id через getFile с последующей загрузкой.
	m = newMockServer(answerResolve, body)
	defer m.close()
	api = newMockClient(t, m)
	if rc, err = api.Download(types.FileID(fileID)); err != nil {
		t.Fatalf(tplFatalDl, err)
	}
	if data, err = io.ReadAll(rc); err != nil {
		t.Fatalf("Чтение по file_id: %v.", err)
	}
	_ = rc.Close()
	if string(data) != body {
		t.Errorf(tplWrong, body, string(data))
	}
	// Ошибки разрешения и пустой источник.
	missing = filepath.Join(t.TempDir(), "missing.bin")
	for _, tc := range []struct {
		answers []string
		file    types.File
	}{
		{file: types.File{FilePath: missing}},
		{answers: []string{answerNoPath}, file: types.FileID(fileID)},
		{answers: []string{answerErr}, file: types.FileID(fileID)},
		{file: types.File{}},
	} {
		m = newMockServer(tc.answers...)
		api = newMockClient(t, m)
		if rc, err = api.Download(tc.file); err == nil {
			_ = rc.Close()
			t.Errorf(tplWantErr, tc.file)
		}
		m.close()
	}
}

// TestDownloadToErrors Проверяет ошибки чтения источника и записи приёмника.
func TestDownloadToErrors(t *testing.T) {
	const (
		errWrite    = "ошибка записи приёмника"
		tplWantErr  = "DownloadTo() не вернул ожидаемую ошибку."
		tplFatalNew = "New() вернул ошибку: %v."
	)

	var (
		m   *mockServer
		api *API
		err error
	)

	m = newMockServer("payload")
	defer m.close()
	api = newMockClient(t, m)
	// Пустой источник возвращает ошибку Download.
	if err = api.DownloadTo(types.File{}, io.Discard); err == nil {
		t.Error(tplWantErr)
	}
	// Ошибка записи в приёмник.
	if api, err = New("TOKEN", WithEndpoint(m.endpoint(), m.endpoint())); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	if err = api.DownloadTo(types.File{FilePath: "a.jpg"}, errWriter{err: errors.New(errWrite)}); err == nil {
		t.Error(tplWantErr)
	}
}

// TestGetFileDirectURLVariants Проверяет все ветки построения прямого URL.
func TestGetFileDirectURLVariants(t *testing.T) {
	const (
		rawURL       = "https://example.com/photo.jpg"
		tplFatalURL  = "GetFileDirectURL(URL) вернул ошибку: %v."
		tplWrongURL  = "URL: ожидалось %q, получено %q."
		tplWantErrID = "GetFileDirectURL(FileID=%q) не вернул ошибку."
		tplWantEmpty = "GetFileDirectURL(пустой файл) не вернул ошибку."
		tplFatalID   = "GetFileDirectURL(FileID) вернул ошибку: %v."
		answerOK     = `{"ok":true,"result":{"file_id":"f","file_unique_id":"u","file_path":"p/f.jpg"}}`
		answerEmpty  = `{"ok":true,"result":{"file_id":"f","file_unique_id":"u"}}`
		answerErr    = `{"ok":false,"error_code":400,"description":"err"}`
	)

	var (
		m   *mockServer
		api *API
		got string
		err error
	)

	m = newMockServer(answerOK, answerEmpty, answerErr)
	defer m.close()
	api = newMockClient(t, m)
	if got, err = api.GetFileDirectURL(types.FileURL(rawURL)); err != nil || got != rawURL {
		t.Errorf(tplFatalURL, err)
	}
	if got, err = api.GetFileDirectURL(types.FileID("f")); err != nil {
		t.Fatalf(tplFatalID, err)
	}
	if !strings.HasSuffix(got, "/botTOKEN/p/f.jpg") {
		t.Errorf(tplWrongURL, "/botTOKEN/p/f.jpg", got)
	}
	if _, err = api.GetFileDirectURL(types.FileID("f")); err == nil {
		t.Errorf(tplWantErrID, "empty path")
	}
	if _, err = api.GetFileDirectURL(types.FileID("f")); err == nil {
		t.Errorf(tplWantErrID, "api error")
	}
	if _, err = api.GetFileDirectURL(types.File{}); err == nil {
		t.Error(tplWantEmpty)
	}
}

// TestDownloadHTTPErrors Проверяет ошибки HTTP-загрузки и контекст handle.
func TestDownloadHTTPErrors(t *testing.T) {
	const (
		errNet      = "сетевая ошибка загрузки"
		tplFatalNew = "New() вернул ошибку: %v."
		tplFatalDl  = "Download() с контекстом вернул ошибку: %v."
		tplWantErr  = "Download() не вернул ожидаемую ошибку."
	)

	var (
		srv *httptest.Server
		m   *mockServer
		api *API
		rc  io.ReadCloser
		err error
	)

	m = newMockServer("ok")
	defer m.close()
	// Контекст handle используется при HTTP-загрузке.
	if api, err = New("TOKEN", WithEndpoint(m.endpoint(), m.endpoint())); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	if rc, err = api.WithContext(t.Context()).Download(types.File{FilePath: "a.jpg"}); err != nil {
		t.Fatalf(tplFatalDl, err)
	}
	_ = rc.Close()
	// Некорректный шаблон адреса.
	if api, err = New("TOKEN", WithEndpoint("://bad", "://bad")); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	if _, err = api.Download(types.File{FilePath: "a.jpg"}); err == nil {
		t.Error(tplWantErr)
	}
	// Сетевая ошибка клиента.
	if api, err = New("TOKEN", WithEndpoint(m.endpoint(), m.endpoint()), WithHTTPClient(failHTTPClient{err: errors.New(errNet)})); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	if _, err = api.Download(types.File{FilePath: "a.jpg"}); err == nil {
		t.Error(tplWantErr)
	}
	// HTTP-статус отличный от 200.
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer srv.Close()
	if api, err = New("TOKEN", WithEndpoint(srv.URL+"/bot%s/%s", srv.URL+"/file/bot%s/%s")); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	if _, err = api.Download(types.File{FilePath: "a.jpg"}); err == nil {
		t.Error(tplWantErr)
	}
}
