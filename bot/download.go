package bot

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/webnice/tba/v11/types"
)

// Шаблоны ошибок загрузки файлов.
const (
	errFileSourceUnknown = "не указан источник файла: требуется file_id, URL или file_path."
	errFileHTTPStatus    = "загрузка файла %q завершилась с кодом %d."
)

// FileMode Режим загрузки файлов с сервера Telegram.
type FileMode int

// Режимы загрузки файлов.
const (
	// FileModeAuto Автоматический выбор: абсолютный file_path локального сервера —
	// чтение с диска, относительный путь облака или прокси — загрузка по HTTP.
	FileModeAuto FileMode = iota
	// FileModeHTTP Загрузка всегда по HTTP через настроенный HTTP-клиент;
	// применяется когда бот и собственный сервер Telegram на разных машинах.
	FileModeHTTP
	// FileModeLocal Загрузка всегда с диска собственного сервера Telegram.
	FileModeLocal
)

// WithFileMode Опция конструктора: режим загрузки файлов вызовами Download и
// DownloadTo. По умолчанию FileModeAuto.
func WithFileMode(mode FileMode) (ret Option) {
	ret = func(a *API) (err error) {
		a.fileMode = mode

		return
	}

	return
}

// Download Скачивание содержимого файла. Файл идентификатором сначала
// разрешается вызовом getFile; содержимое читается с диска или по HTTP в
// зависимости от режима загрузки и вида пути файла.
func (api *API) Download(file types.File) (ret io.ReadCloser, err error) {
	var (
		fh *os.File
	)

	switch {
	// URL файла: прямая загрузка.
	case file.Value() != "" && isURLValue(file):
		return api.downloadHTTP(file.Value())
	// Путь файла на сервере API: диск или HTTP по режиму.
	case file.FilePath != "":
		if api.isLocalPath(file.FilePath) {
			if fh, err = os.Open(file.FilePath); err != nil {
				return
			}
			ret = fh
			return
		}
		return api.downloadHTTP(file.FilePath)
	// Идентификатор файла: разрешение через getFile и повторная загрузка.
	case file.FileID != "":
		if file, err = api.GetFile(GetFileRequest{FileID: file.FileID}); err != nil {
			return
		}
		if file.FilePath == "" {
			err = catalog.InvalidRequest.Bind(errFileSourceUnknown)
			return
		}
		return api.Download(file)
	}
	err = catalog.InvalidRequest.Bind(errFileSourceUnknown)

	return
}

// DownloadTo Скачивание содержимого файла в указанный поток.
func (api *API) DownloadTo(file types.File, dst io.Writer) (err error) {
	var (
		src io.ReadCloser
	)

	if src, err = api.Download(file); err != nil {
		return
	}
	defer func() { _ = src.Close() }()
	_, err = io.Copy(dst, src)

	return
}

// GetFileDirectURL Прямой URL загрузки файла через файловый эндпоинт;
// файлу-идентификатору предшествует вызов getFile. Для кастомных загрузчиков
// и файловых хранилищ.
func (api *API) GetFileDirectURL(file types.File) (ret string, err error) {
	var (
		resolved types.File
	)

	switch {
	case file.Value() != "" && isURLValue(file):
		ret = file.Value()
	case file.FilePath != "":
		ret = api.fileURL(file.FilePath)
	case file.FileID != "":
		if resolved, err = api.GetFile(GetFileRequest{FileID: file.FileID}); err != nil {
			return
		}
		if resolved.FilePath == "" {
			err = catalog.InvalidRequest.Bind(errFileSourceUnknown)
			return
		}
		ret = api.fileURL(resolved.FilePath)
	default:
		err = catalog.InvalidRequest.Bind(errFileSourceUnknown)
	}

	return
}

// isLocalPath Выбор чтения файла с диска по режиму загрузки и виду пути.
func (api *API) isLocalPath(path string) (ret bool) {
	switch api.fileMode {
	case FileModeLocal:
		ret = true
	case FileModeHTTP:
		ret = false
	default:
		ret = filepath.IsAbs(path)
	}

	return
}

// isURLValue Является ли файл ссылкой URL.
func isURLValue(file types.File) (ret bool) {
	ret = strings.HasPrefix(file.Value(), "https://") || strings.HasPrefix(file.Value(), "http://")

	return
}

// downloadHTTP Загрузка содержимого файла по HTTP через настроенный клиент.
func (api *API) downloadHTTP(path string) (ret io.ReadCloser, err error) {
	var (
		request *http.Request
		resp    *http.Response
		ctx     context.Context
	)

	if ctx = api.ctx; ctx == nil {
		ctx = context.Background()
	}
	if request, err = http.NewRequestWithContext(ctx, http.MethodGet, api.fileURL(path), nil); err != nil {
		return
	}
	if resp, err = api.client.Do(request); err != nil {
		return
	}
	if resp.StatusCode != http.StatusOK {
		drainAndClose(resp.Body)
		err = catalog.InvalidRequest.Bind(fmt.Sprintf(errFileHTTPStatus, path, resp.StatusCode))
		return
	}
	ret = resp.Body

	return
}
