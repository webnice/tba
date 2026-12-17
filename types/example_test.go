package types_test

import (
	"encoding/json"
	"fmt"

	"github.com/webnice/tba/v11/types"
)

// ExampleChatID_String Строковое представление идентификатора чата.
func ExampleChatID_String() {
	fmt.Println(types.ChatID{ID: 100})
	fmt.Println(types.ChatID{Username: "channel"})

	// Output:
	// 100
	// @channel
}

// ExampleFileID Сериализация файла по идентификатору.
func ExampleFileID() {
	var (
		data []byte
		err  error
	)

	if data, err = json.Marshal(types.FileID("BQADAgADQAADy0iAAAE")); err != nil {
		fmt.Println("ошибка:", err)

		return
	}
	fmt.Println(string(data))

	// Output: "BQADAgADQAADy0iAAAE"
}

// ExampleFileFromPath Источник файла из локального пути; в JSON-дереве
// запроса файл для загрузки сериализуется пустой строкой — передача идёт
// отдельной частью multipart.
func ExampleFileFromPath() {
	var (
		file types.File
		data []byte
		err  error
	)

	file = types.FileFromPath("/tmp/photo.jpg")
	if data, err = json.Marshal(file); err != nil {
		fmt.Println("ошибка:", err)

		return
	}
	fmt.Println(string(data))

	// Output: ""
}
