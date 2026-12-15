package types

import "io"

// fileKind Тип источника данных файла.
type fileKind int

// Значения типа источника данных файла.
const (
	fileKindID     fileKind = iota + 1 // Уже загруженный идентификатор файла.
	fileKindURL                        // URL файла.
	fileKindPath                       // Путь к файлу на диске.
	fileKindBytes                      // Данные файла в памяти.
	fileKindReader                     // Поток данных файла.
)

// File Файл для отправки в Telegram: идентификатор файла, URL, путь на
// диске, данные в памяти или поток. Multipart-передача реализуется
// пакетом bot на этапе отправки.
type File struct {
	// kind Тип источника данных файла.
	kind fileKind
	// value Идентификатор, URL или путь к файлу.
	value string
	// data Данные файла в памяти.
	data []byte
	// reader Поток данных файла.
	reader io.Reader
}

// FileID Создание файла из идентификатора ранее загруженного файла.
func FileID(id string) (ret File) {
	return File{kind: fileKindID, value: id}
}

// FileURL Создание файла по URL.
func FileURL(url string) (ret File) {
	return File{kind: fileKindURL, value: url}
}

// FileFromPath Создание файла из пути на диске.
func FileFromPath(path string) (ret File) {
	return File{kind: fileKindPath, value: path}
}

// FileFromBytes Создание файла из данных в памяти.
func FileFromBytes(data []byte) (ret File) {
	return File{kind: fileKindBytes, data: data}
}

// FileFromReader Создание файла из потока данных.
func FileFromReader(reader io.Reader) (ret File) {
	return File{kind: fileKindReader, reader: reader}
}
