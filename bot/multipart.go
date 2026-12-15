package bot

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/webnice/tba/v11/types"
)

// Шаблоны имён multipart-частей и ошибок сборки.
const (
	tplAttachPart = "file%d"
	errPartFile   = "не удалось прочитать файл параметра %q: %v."
	errPartWrite  = "не удалось записать часть параметра %q: %v."
)

// uploadCollector Собранные файлы для передачи: имя части и файл.
type uploadCollector struct {
	counter int
	files   map[string]types.File
}

// hasUpload Рекурсивный поиск в значении файла, требующего передачи
// содержимого (путь, байты или поток).
func hasUpload(rv reflect.Value) (ret bool) {
	var (
		n int
	)

	if !rv.IsValid() {
		return
	}
	for rv.Kind() == reflect.Pointer || rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			return
		}
		rv = rv.Elem()
	}
	if rv.Type() == reflect.TypeFor[types.File]() {
		ret = rv.Interface().(types.File).IsUpload()
		return
	}
	//goland:noinspection GoSwitchMissingCasesForIotaConsts
	switch rv.Kind() {
	case reflect.Struct:
		for n = 0; n < rv.NumField(); n++ {
			if ret = hasUpload(rv.Field(n)); ret {
				return
			}
		}
	case reflect.Slice, reflect.Array:
		for n = 0; n < rv.Len(); n++ {
			if ret = hasUpload(rv.Index(n)); ret {
				return
			}
		}
	}

	return
}

// encodeMultipart Кодирование запроса в тело multipart/form-data: скалярные
// параметры — текстовые части, файлы с содержимым — файловые части, вложенные
// объекты и списки — JSON-части, файлы внутри них — ссылки attach://.
//
//goland:noinspection DuplicatedCode
func (api *API) encodeMultipart(req any) (body *bytes.Buffer, contentType string, err error) {
	var (
		writer    *multipart.Writer
		collector *uploadCollector
		rv        reflect.Value
		rt        reflect.Type
		field     reflect.StructField
		fv        reflect.Value
		tag       string
		name      string
		n         int
	)

	body = &bytes.Buffer{}
	//goland:noinspection GoResourceLeak
	writer = multipart.NewWriter(body)
	collector = &uploadCollector{files: make(map[string]types.File)}
	rv, rt = reflect.ValueOf(req), reflect.TypeOf(req)
	if rv.Kind() == reflect.Pointer {
		rv, rt = rv.Elem(), rt.Elem()
	}
	for n = 0; n < rt.NumField(); n++ {
		field = rt.Field(n)
		tag = field.Tag.Get("json")
		if tag == "-" {
			continue
		}
		name = strings.Split(tag, ",")[0]
		if name == "" {
			continue
		}
		fv = rv.Field(n)
		if strings.Contains(tag, ",omitempty") && fv.IsZero() {
			continue
		}
		if err = api.writeFieldPart(writer, collector, name, fv); err != nil {
			return
		}
	}
	// Запись собранных файлов содержимым.
	if err = writeFileParts(writer, collector); err != nil {
		return
	}
	if err = writer.Close(); err != nil {
		return
	}
	contentType = writer.FormDataContentType()

	return
}

// writeFieldPart Запись одного параметра: текстовая часть или заготовка
// файловой части со ссылкой attach:// для вложенных объектов.
//
//goland:noinspection GoErrorStringFormat
func (api *API) writeFieldPart(w *multipart.Writer, c *uploadCollector, name string, rv reflect.Value) (err error) {
	var (
		value string
		tree  any
		data  []byte
	)

	// Разыменование указателей и извлечение динамического типа интерфейсов.
	for rv.Kind() == reflect.Pointer || rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			return
		}
		rv = rv.Elem()
	}
	// Прямое файловое поле: содержимое — файловая часть, иначе строка.
	if rv.Type() == reflect.TypeFor[types.File]() {
		if err = writeFileValue(w, c, name, rv.Interface().(types.File)); err != nil {
			err = fmt.Errorf(errPartWrite, name, err)
		}
		return
	}
	// Вложенные объекты и списки с файлами: JSON со ссылками attach://.
	if hasUpload(rv) {
		tree = buildUploadTree(rv, c)
		if data, err = json.Marshal(tree); err != nil {
			return
		}
		value = string(data)
	} else if value, err = encodeValue(rv); err != nil {
		err = fmt.Errorf(errPartWrite, name, err)
		return
	}
	err = w.WriteField(name, value)

	return
}

// buildUploadTree Преобразование значения в дерево для сериализации: файлы с
// содержимым заменяются ссылками attach://имя, файлы-ссылки — строками.
func buildUploadTree(rv reflect.Value, c *uploadCollector) (ret any) {
	var (
		n      int
		fields map[string]any
		list   []any
		key    string
		mkey   reflect.Value
		tag    string
	)

	if !rv.IsValid() {
		return
	}
	for rv.Kind() == reflect.Pointer || rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			return
		}
		rv = rv.Elem()
	}
	if rv.Type() == reflect.TypeFor[types.File]() {
		ret = fileAttachValue(rv.Interface().(types.File), c)
		return
	}
	switch rv.Kind() {
	case reflect.Struct:
		fields = make(map[string]any)
		for n = 0; n < rv.NumField(); n++ {
			tag = rv.Type().Field(n).Tag.Get("json")
			if tag == "-" {
				continue
			}
			key = strings.Split(tag, ",")[0]
			if key == "" {
				continue
			}
			fields[key] = buildUploadTree(rv.Field(n), c)
		}
		ret = fields
	case reflect.Slice, reflect.Array:
		list = make([]any, 0, rv.Len())
		for n = 0; n < rv.Len(); n++ {
			list = append(list, buildUploadTree(rv.Index(n), c))
		}
		ret = list
	case reflect.Map:
		fields = make(map[string]any)
		for _, mkey = range rv.MapKeys() {
			fields[fmt.Sprintf("%v", mkey.Interface())] = buildUploadTree(rv.MapIndex(mkey), c)
		}
		ret = fields
	default:
		ret = rv.Interface()
	}

	return
}

// fileAttachValue Значение файла для JSON-дерева: ссылка attach:// для
// содержимого, строка для идентификатора и URL.
func fileAttachValue(f types.File, c *uploadCollector) (ret any) {
	var (
		name string
	)

	if !f.IsUpload() {
		ret = f.Value()
		return
	}
	name = fmt.Sprintf(tplAttachPart, c.counter)
	c.counter++
	c.files[name] = f
	ret = "attach://" + name

	return
}

// writeFileValue Запись прямого файлового параметра: содержимое — файловая
// часть с именем параметра, идентификатор и URL — обычное текстовое поле.
func writeFileValue(w *multipart.Writer, c *uploadCollector, name string, f types.File) (err error) {
	if !f.IsUpload() {
		err = w.WriteField(name, f.Value())
		return
	}
	c.files[name] = f
	err = w.WriteField(name, "attach://"+name)

	return
}

// writeFileParts Запись собранных файловых частей содержимым.
//
//goland:noinspection GoErrorStringFormat
func writeFileParts(w *multipart.Writer, c *uploadCollector) (err error) {
	var (
		name string
		part io.Writer
		file types.File
	)

	for name, file = range c.files {
		if part, err = w.CreateFormFile(name, filePartName(name, file)); err != nil {
			return
		}
		if err = copyFileContent(part, file); err != nil {
			err = fmt.Errorf(errPartFile, name, err)
			return
		}
	}

	return
}

// filePartName Имя файла в multipart-части.
func filePartName(part string, f types.File) (ret string) {
	switch {
	case f.IsPath():
		ret = filepath.Base(f.Value())
	default:
		ret = part
	}

	return
}

// copyFileContent Копирование содержимого файла в часть формы.
func copyFileContent(dst io.Writer, f types.File) (err error) {
	var (
		fh *os.File
	)

	switch {
	case f.IsPath():
		if fh, err = os.Open(f.Value()); err != nil {
			return
		}
		defer func() { _ = fh.Close() }()
		_, err = io.Copy(dst, fh)
	case f.Data() != nil:
		_, err = dst.Write(f.Data())
	case f.Reader() != nil:
		_, err = io.Copy(dst, f.Reader())
	}

	return
}
