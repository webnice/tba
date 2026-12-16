// Пример отправки файлов: путь на диске, байты в памяти и произвольный reader.
// Запуск: TBA_TOKEN=<токен> TBA_CHAT_ID=<идентификатор чата> go run ./examples/files
package main

import (
	"bytes"
	"log"
	"os"
	"strconv"

	tba "github.com/webnice/tba/v11"
	"github.com/webnice/tba/v11/bot"
	"github.com/webnice/tba/v11/types"
)

func main() {
	const (
		tplFatalClient = "Создание клиента: %v."
		tplFatalChatID = "Идентификатор чата: %v."
		tplFatalSend   = "Отправка файла: %v."
	)

	var (
		api    *bot.API
		chatID int64
		err    error
	)

	if api, err = tba.NewBot(os.Getenv("TBA_TOKEN")); err != nil {
		log.Fatalf(tplFatalClient, err)
	}
	if chatID, err = strconv.ParseInt(os.Getenv("TBA_CHAT_ID"), 10, 64); err != nil {
		log.Fatalf(tplFatalChatID, err)
	}
	// Фотография с диска.
	if _, err = api.SendPhoto(bot.SendPhotoRequest{
		ChatID: tba.Ref(types.ChatID{ID: chatID}),
		Photo:  types.FileFromPath("photo.jpg"),
	}); err != nil {
		log.Fatalf(tplFatalSend, err)
	}
	// Документ из байтов в памяти.
	if _, err = api.SendDocument(bot.SendDocumentRequest{
		ChatID:   tba.Ref(types.ChatID{ID: chatID}),
		Document: types.FileFromBytes([]byte("содержимое документа")),
	}); err != nil {
		log.Fatalf(tplFatalSend, err)
	}
	// Документ из произвольного reader.
	if _, err = api.SendDocument(bot.SendDocumentRequest{
		ChatID:   tba.Ref(types.ChatID{ID: chatID}),
		Document: types.FileFromReader(bytes.NewReader([]byte("из reader"))),
	}); err != nil {
		log.Fatalf(tplFatalSend, err)
	}
	// Повторная отправка ранее загруженного файла по file_id.
	if _, err = api.SendDocument(bot.SendDocumentRequest{
		ChatID:   tba.Ref(types.ChatID{ID: chatID}),
		Document: types.FileID("BQADAgADQAADy0iAAAE"),
	}); err != nil {
		log.Fatalf(tplFatalSend, err)
	}
}
