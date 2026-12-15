package types

import (
	"encoding/json"
	"io"
)

// Тип источника данных файла.
type fileKind int

// Значения типа источника данных файла.
const (
	fileKindID     fileKind = iota + 1 // Уже загруженный идентификатор файла.
	fileKindURL                        // URL файла.
	fileKindPath                       // Путь к файлу на диске.
	fileKindBytes                      // Данные файла в памяти.
	fileKindReader                     // Поток данных файла.
)

// File Файл Telegram: объект ответа API (file_id, file_path и др.) и
// одновременно файл для отправки — идентификатор, URL, путь на диске, данные
// в памяти или поток. Multipart-передача содержимого реализуется пакетом bot.
type File struct {
	// FileID Идентификатор файла, уникальный для всех файлоподобных объектов.
	FileID string `json:"file_id"`
	// FileUniqueID Уникальный идентификатор файла, одинаковый для одного файла во всех чатах.
	FileUniqueID string `json:"file_unique_id"`
	// FileSize Размер файла в байтах.
	FileSize int64 `json:"file_size,omitempty"`
	// FilePath Путь к файлу на сервере API; присутствует только для загруженных файлов.
	FilePath string `json:"file_path,omitempty"`

	// kind Тип источника данных отправляемого файла.
	kind fileKind
	// value Идентификатор, URL или путь к отправляемому файлу.
	value string
	// data Данные отправляемого файла в памяти.
	data []byte
	// reader Поток данных отправляемого файла.
	reader io.Reader
}

// FileID Создание файла из идентификатора ранее загруженного файла.
func FileID(id string) (ret File) {
	ret = File{kind: fileKindID, value: id, FileID: id}

	return
}

// FileURL Создание файла по URL.
func FileURL(url string) (ret File) {
	ret = File{kind: fileKindURL, value: url}

	return
}

// FileFromPath Создание файла из пути на диске.
func FileFromPath(path string) (ret File) {
	ret = File{kind: fileKindPath, value: path}

	return
}

// FileFromBytes Создание файла из данных в памяти.
func FileFromBytes(data []byte) (ret File) {
	ret = File{kind: fileKindBytes, data: data}

	return
}

// FileFromReader Создание файла из потока данных.
func FileFromReader(reader io.Reader) (ret File) {
	ret = File{kind: fileKindReader, reader: reader}

	return
}

// MarshalJSON Сериализация файла: объект ответа сериализуется полями схемы,
// файл для отправки — идентификатором или URL строкой, остальные источники —
// пустой строкой (multipart-передача выполняется пакетом bot).
//
//goland:noinspection GoMixedReceiverTypes
func (f File) MarshalJSON() (ret []byte, err error) {
	var aliasType = struct {
		FileID       string `json:"file_id"`
		FileUniqueID string `json:"file_unique_id"`
		FileSize     int64  `json:"file_size,omitempty"`
		FilePath     string `json:"file_path,omitempty"`
	}{f.FileID, f.FileUniqueID, f.FileSize, f.FilePath}

	switch f.kind {
	case fileKindID, fileKindURL:
		ret, err = json.Marshal(f.value)
	case fileKindPath, fileKindBytes, fileKindReader:
		ret, err = json.Marshal("")
	default:
		ret, err = json.Marshal(aliasType)
	}

	return
}

// UnmarshalJSON Десериализация файла: строка трактуется как идентификатор
// файла, объект — как поля файла ответа API.
//
//goland:noinspection GoMixedReceiverTypes
func (f *File) UnmarshalJSON(data []byte) (err error) {
	var aliasType struct {
		FileID       string `json:"file_id"`
		FileUniqueID string `json:"file_unique_id"`
		FileSize     int64  `json:"file_size,omitempty"`
		FilePath     string `json:"file_path,omitempty"`
	}

	if len(data) > 0 && data[0] == '"' {
		*f = FileID("")
		if err = json.Unmarshal(data, &f.value); err == nil {
			f.FileID = f.value
		}
		return
	}
	if err = json.Unmarshal(data, &aliasType); err != nil {
		return
	}
	f.FileID, f.FileUniqueID = aliasType.FileID, aliasType.FileUniqueID
	f.FileSize, f.FilePath = aliasType.FileSize, aliasType.FilePath

	return
}

// IsUpload Требуется ли передача содержимого файла (multipart): путь, байты
// или поток; идентификаторы и URL отправляются строковым параметром.
//
//goland:noinspection GoMixedReceiverTypes
func (f File) IsUpload() (ret bool) {
	ret = f.kind == fileKindPath || f.kind == fileKindBytes || f.kind == fileKindReader

	return
}

// IsSet Заполнен ли файл каким-либо источником данных.
//
//goland:noinspection GoMixedReceiverTypes
func (f File) IsSet() (ret bool) {
	ret = f.kind != 0 || f.FileID != "" || f.FilePath != ""

	return
}

// IsPath Является ли источником файла путь на диске.
//
//goland:noinspection GoMixedReceiverTypes
func (f File) IsPath() (ret bool) {
	ret = f.kind == fileKindPath

	return
}

// Value Идентификатор, URL или путь к отправляемому файлу.
//
//goland:noinspection GoMixedReceiverTypes
func (f File) Value() (ret string) {
	ret = f.value

	return
}

// Data Данные отправляемого файла в памяти.
//
//goland:noinspection GoMixedReceiverTypes
func (f File) Data() (ret []byte) {
	ret = f.data

	return
}

// Reader Поток данных отправляемого файла.
//
//goland:noinspection GoMixedReceiverTypes
func (f File) Reader() (ret io.Reader) {
	ret = f.reader

	return
}
