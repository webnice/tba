package types_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/webnice/tba/v11/types"
)

// TestFileConstructors Проверяет конструкторы файлов и методы доступа к источнику.
func TestFileConstructors(t *testing.T) {
	const (
		fid         = "file-id"
		rawURL      = "https://example.com/photo.jpg"
		path        = "/tmp/photo.jpg"
		payload     = "bytes-data"
		tplWrongVal = "%s: ожидалось %q, получено %q."
		tplWrongFlg = "%s: неверный признак файла."
	)

	var (
		f    types.File
		data []byte
		err  error
	)

	// Идентификатор файла.
	f = types.FileID(fid)
	if f.Value() != fid || f.IsUpload() || !f.IsSet() || f.IsPath() {
		t.Errorf(tplWrongFlg, "FileID")
	}
	// URL файла.
	f = types.FileURL(rawURL)
	if f.Value() != rawURL || f.IsUpload() || !f.IsSet() || f.IsPath() {
		t.Errorf(tplWrongFlg, "FileURL")
	}
	// Путь на диске.
	f = types.FileFromPath(path)
	if f.Value() != path || !f.IsUpload() || !f.IsSet() || !f.IsPath() {
		t.Errorf(tplWrongFlg, "FileFromPath")
	}
	// Байты в памяти.
	f = types.FileFromBytes([]byte(payload))
	if !f.IsUpload() || !f.IsSet() || f.IsPath() || string(f.Data()) != payload {
		t.Errorf(tplWrongFlg, "FileFromBytes")
	}
	// Поток данных.
	f = types.FileFromReader(strings.NewReader(payload))
	if !f.IsUpload() || !f.IsSet() || f.IsPath() || f.Reader() == nil {
		t.Errorf(tplWrongFlg, "FileFromReader")
	}
	// Пустой файл не установлен.
	if (types.File{}).IsSet() {
		t.Errorf(tplWrongFlg, "File{}")
	}
	// Сериализация разных источников.
	for _, tc := range []struct {
		file types.File
		want string
	}{
		{types.FileID(fid), `"file-id"`},
		{types.FileURL(rawURL), `"https://example.com/photo.jpg"`},
		{types.FileFromPath(path), `""`},
		{types.FileFromBytes([]byte(payload)), `""`},
		{types.FileFromReader(strings.NewReader(payload)), `""`},
		{types.File{FileID: "obj", FileUniqueID: "u", FileSize: 5, FilePath: "p"}, `{"file_id":"obj","file_unique_id":"u","file_size":5,"file_path":"p"}`},
	} {
		if data, err = json.Marshal(tc.file); err != nil {
			t.Fatalf("MarshalJSON() вернул ошибку: %v.", err)
		}
		if string(data) != tc.want {
			t.Errorf(tplWrongVal, "MarshalJSON", tc.want, string(data))
		}
	}
}

// TestFileUnmarshal Проверяет десериализацию файла из строки и объекта, а также ошибки.
func TestFileUnmarshal(t *testing.T) {
	const (
		tplFatalDec = "UnmarshalJSON(%s) вернул ошибку: %v."
		tplWantErr  = "UnmarshalJSON(%s) не вернул ошибку."
		tplWrongID  = "FileID: ожидалось %q, получено %q."
	)

	var (
		f   types.File
		err error
	)

	if err = json.Unmarshal([]byte(`"abc"`), &f); err != nil {
		t.Fatalf(tplFatalDec, "string", err)
	}
	if f.FileID != "abc" || !bytes.Equal(f.Data(), nil) {
		t.Errorf(tplWrongID, "abc", f.FileID)
	}
	if err = json.Unmarshal([]byte(`{"file_id":"obj","file_unique_id":"u","file_size":7,"file_path":"p"}`), &f); err != nil {
		t.Fatalf(tplFatalDec, "object", err)
	}
	if f.FileID != "obj" || f.FileUniqueID != "u" || f.FileSize != 7 || f.FilePath != "p" {
		t.Errorf("Объект файла разобран некорректно: %+v.", f)
	}
	for _, bad := range []string{`"unterminated`, `{"file_id":123}`, `123`} {
		if err = json.Unmarshal([]byte(bad), &f); err == nil {
			t.Errorf(tplWantErr, bad)
		}
	}
}
