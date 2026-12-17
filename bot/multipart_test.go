package bot

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"reflect"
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

// Поток, возвращающий ошибку чтения.
type errReader struct {
	err error
}

// Read Реализация io.Reader.
func (r errReader) Read(p []byte) (int, error) {
	return 0, r.err
}

// TestHasUpload Проверяет рекурсивный поиск файлов для загрузки.
func TestHasUpload(t *testing.T) {
	const tplWrong = "hasUpload(%v): ожидалось %v."

	var (
		cases []struct {
			val  any
			want bool
		}
	)

	cases = []struct {
		val  any
		want bool
	}{
		{val: nil, want: false},
		{val: (*types.File)(nil), want: false},
		{val: struct{ F types.File }{F: types.FileFromBytes([]byte("x"))}, want: true},
		{val: struct{ F []types.File }{F: []types.File{types.FileID("id"), types.FileFromReader(strings.NewReader("r"))}}, want: true},
		{val: struct{ F [1]types.File }{F: [1]types.File{types.FileFromPath("p")}}, want: true},
		{val: struct{ F types.File }{F: types.FileID("id")}, want: false},
	}
	if hasUpload(reflect.Value{}) {
		t.Errorf(tplWrong, "invalid", false)
	}
	for _, tc := range cases {
		if got := hasUpload(reflect.ValueOf(tc.val)); got != tc.want {
			t.Errorf(tplWrong, tc.val, tc.want)
		}
	}
}

// TestEncodeMultipartBranches Проверяет теги, указатели и ошибки сборки multipart.
func TestEncodeMultipartBranches(t *testing.T) {
	const (
		errRead     = "ошибка чтения потока"
		tplFatalEnc = "encodeMultipart() вернул ошибку: %v."
		tplWantErr  = "encodeMultipart() не вернул ожидаемую ошибку."
		tplSkip     = "Поле %q не должно попадать в multipart."
	)

	var (
		api   *API
		body  *bytes.Buffer
		ct    string
		part  *multipart.Part
		mr    *multipart.Reader
		found map[string]bool
		err   error
	)

	api = &API{}
	type req struct {
		Skip  string     `json:"-"`
		Empty string     `json:""`
		Omit  string     `json:"omit,omitempty"`
		Doc   types.File `json:"doc"`
	}
	// Указатель на структуру, служебные теги и omitempty.
	if body, ct, err = api.encodeMultipart(&req{Skip: "s", Empty: "e", Doc: types.FileFromBytes([]byte("data"))}); err != nil {
		t.Fatalf(tplFatalEnc, err)
	}
	mr = multipart.NewReader(body, strings.TrimPrefix(ct, "multipart/form-data; boundary="))
	found = make(map[string]bool)
	for {
		if part, err = mr.NextPart(); err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("Чтение части: %v.", err)
		}
		found[part.FormName()] = true
	}
	for _, key := range []string{"Skip", "Empty", "omit"} {
		if found[key] {
			t.Errorf(tplSkip, key)
		}
	}
	// Ошибка кодирования обычного поля.
	if _, _, err = api.encodeMultipart(struct {
		Ch chan int `json:"ch"`
	}{Ch: make(chan int)}); err == nil {
		t.Error(tplWantErr)
	}
	// Ошибка чтения файла при записи файловых частей.
	if _, _, err = api.encodeMultipart(struct {
		Doc types.File `json:"doc"`
	}{Doc: types.FileFromReader(errReader{err: errors.New(errRead)})}); err == nil {
		t.Error(tplWantErr)
	}
	// Ошибка маршалинга JSON-дерева вложенного объекта с файлом и каналом.
	if _, _, err = api.encodeMultipart(struct {
		Items []struct {
			Doc types.File `json:"doc"`
			Ch  chan int   `json:"ch"`
		} `json:"items"`
	}{Items: []struct {
		Doc types.File `json:"doc"`
		Ch  chan int   `json:"ch"`
	}{{Doc: types.FileFromBytes([]byte("x")), Ch: make(chan int)}}}); err == nil {
		t.Error(tplWantErr)
	}
}

// TestBuildUploadTree Проверяет преобразование вложенных структур, карт и слайсов.
func TestBuildUploadTree(t *testing.T) {
	const (
		tplWrong = "buildUploadTree(%v): получено %v."
		tplWant  = "Ожидалась ссылка attach:// в дереве: %v."
	)

	var (
		c   *uploadCollector
		got any
	)

	c = &uploadCollector{files: make(map[string]types.File)}
	if got = buildUploadTree(reflect.Value{}, c); got != nil {
		t.Errorf(tplWrong, "invalid", got)
	}
	if got = buildUploadTree(reflect.ValueOf((*types.File)(nil)), c); got != nil {
		t.Errorf(tplWrong, "nil file", got)
	}
	if got = buildUploadTree(reflect.ValueOf(types.FileID("abc")), c); got != "abc" {
		t.Errorf(tplWrong, "file id", got)
	}
	// Структура со служебными тегами, слайсом и картой.
	type inner struct {
		Skip string                `json:"-"`
		Name string                `json:""`
		Doc  types.File            `json:"doc"`
		IDs  []string              `json:"ids"`
		Meta map[string]types.File `json:"meta"`
	}
	got = buildUploadTree(reflect.ValueOf(inner{
		Skip: "s",
		Name: "n",
		Doc:  types.FileFromBytes([]byte("d")),
		IDs:  []string{"1"},
		Meta: map[string]types.File{"k": types.FileFromBytes([]byte("m"))},
	}), c)
	if !strings.Contains(fmt.Sprintf("%v", got), "attach://file0") || !strings.Contains(fmt.Sprintf("%v", got), "attach://file1") {
		t.Errorf(tplWant, got)
	}
}

// TestWriteFilePartsAndCopy Проверяет имена частей, запись значений и ошибки копирования.
func TestWriteFilePartsAndCopy(t *testing.T) {
	const (
		errCopy     = "сбой чтения"
		tplWrongFN  = "filePartName(%q): ожидалось %q, получено %q."
		tplFatalCp  = "copyFileContent() вернул ошибку: %v."
		tplWantErr  = "Ожидалась ошибка."
		tplWrongBuf = "Содержимое: ожидалось %q, получено %q."
	)

	var (
		buf *bytes.Buffer
		c   *uploadCollector
		w   *multipart.Writer
		f   types.File
		dir string
		err error
	)

	dir = t.TempDir()
	if err = os.WriteFile(filepath.Join(dir, "photo.jpg"), []byte("img"), 0o600); err != nil {
		t.Fatalf("Запись файла: %v.", err)
	}
	if got := filePartName("doc", types.FileFromPath(filepath.Join(dir, "photo.jpg"))); got != "photo.jpg" {
		t.Errorf(tplWrongFN, "path", "photo.jpg", got)
	}
	if got := filePartName("doc", types.FileFromBytes([]byte("x"))); got != "doc" {
		t.Errorf(tplWrongFN, "bytes", "doc", got)
	}
	// Запись файла-ссылки как текстового поля.
	buf = &bytes.Buffer{}
	w = multipart.NewWriter(buf)
	c = &uploadCollector{files: make(map[string]types.File)}
	if err = writeFileValue(w, c, "doc", types.FileID("fid")); err != nil {
		t.Fatalf("writeFileValue(id): %v.", err)
	}
	if err = writeFileValue(w, c, "up", types.FileFromBytes([]byte("up"))); err != nil {
		t.Fatalf("writeFileValue(up): %v.", err)
	}
	_ = w.Close()
	// Ошибка создания части при сбое записи в поток.
	w = multipart.NewWriter(errWriter{err: errors.New(errCopy)})
	if err = writeFileParts(w, c); err == nil {
		t.Error(tplWantErr)
	}
	// Копирование из файла, байтов и потока.
	for _, f = range []types.File{
		types.FileFromPath(filepath.Join(dir, "photo.jpg")),
		types.FileFromBytes([]byte("img")),
		types.FileFromReader(strings.NewReader("img")),
	} {
		buf = &bytes.Buffer{}
		if err = copyFileContent(buf, f); err != nil {
			t.Fatalf(tplFatalCp, err)
		}
		if buf.String() != "img" {
			t.Errorf(tplWrongBuf, "img", buf.String())
		}
	}
	// Ошибки открытия файла и чтения потока.
	if err = copyFileContent(io.Discard, types.FileFromPath(filepath.Join(dir, "missing"))); err == nil {
		t.Error(tplWantErr)
	}
	if err = copyFileContent(io.Discard, types.FileFromReader(errReader{err: errors.New(errCopy)})); err == nil {
		t.Error(tplWantErr)
	}
}

// TestMultipartErrorBranches Проверяет nil-поля и ошибки записи прямого файлового поля.
func TestMultipartErrorBranches(t *testing.T) {
	const (
		errWrite    = "сбой записи части"
		tplFatalEnc = "encodeMultipart(nil-поле) вернул ошибку: %v."
		tplWantErr  = "writeFieldPart() не вернул ошибку записи."
	)

	var (
		api *API
		w   *multipart.Writer
		c   *uploadCollector
		err error
	)

	api = &API{}
	// Nil-указатель без omitempty пропускается в writeFieldPart.
	if _, _, err = api.encodeMultipart(struct {
		P *string `json:"p"`
	}{}); err != nil {
		t.Fatalf(tplFatalEnc, err)
	}
	// Ошибка записи прямого файлового поля.
	w = multipart.NewWriter(errWriter{err: errors.New(errWrite)})
	c = &uploadCollector{files: make(map[string]types.File)}
	if err = api.writeFieldPart(w, c, "doc", reflect.ValueOf(types.FileFromBytes([]byte("x")))); err == nil {
		t.Error(tplWantErr)
	}
}
