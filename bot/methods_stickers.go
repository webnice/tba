package bot

import (
	"errors"

	"github.com/webnice/tba/v11/types"
)

// UploadStickerFileRequest Параметры вызова UploadStickerFile.
type UploadStickerFileRequest struct {
	// UserID Идентификатор пользователя, загружающего файл стикера.
	UserID int64 `json:"user_id"`
	// Sticker Файл стикера для загрузки; передача файла для загрузки, file_id или URL.
	Sticker types.File `json:"sticker"`
	// StickerFormat Формат загружаемого файла стикера.
	StickerFormat string `json:"sticker_format"`
}

// Validate Проверка обязательного формата стикера.
//
//goland:noinspection DuplicatedCode
func (r UploadStickerFileRequest) Validate() (err error) {
	const errStickerFormatRequired = "требуется параметр sticker_format"

	if r.StickerFormat == "" {
		err = errors.New(errStickerFormatRequired)
	}

	return
}

// UploadStickerFile Загрузка файла стикера. При успехе возвращает загруженный
// файл.
func (api *API) UploadStickerFile(req UploadStickerFileRequest) (ret types.File, err error) {
	const methodName = "uploadStickerFile"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// EditMessageMediaRequest Параметры вызова EditMessageMedia.
type EditMessageMediaRequest struct {
	// BusinessConnectionID Идентификатор бизнес-соединения, через которое редактируется сообщение.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// ChatID Идентификатор целевого чата или имя пользователя в формате @username.
	ChatID *types.ChatID `json:"chat_id,omitempty"`
	// MessageID Идентификатор редактируемого сообщения в чате.
	MessageID *int64 `json:"message_id,omitempty"`
	// InlineMessageID Идентификатор встроенного сообщения для редактирования.
	InlineMessageID *string `json:"inline_message_id,omitempty"`
	// Media Новое содержимое сообщения.
	Media types.InputMedia `json:"media"`
	// ReplyMarkup Новая встроенная клавиатура.
	ReplyMarkup *types.InlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

// Validate Проверка однозначности цели редактирования.
//
//goland:noinspection DuplicatedCode
func (r EditMessageMediaRequest) Validate() (err error) {
	const (
		errTargetConflict      = "указаны одновременно inline_message_id и пара chat_id + message_id"
		errTargetRequired      = "требуется либо inline_message_id, либо пара chat_id + message_id"
		errMessageIDChatIDPair = "параметр message_id требует указания chat_id"
	)

	switch {
	case r.InlineMessageID != nil && (r.ChatID != nil || r.MessageID != nil):
		err = errors.New(errTargetConflict)
	case r.InlineMessageID == nil && r.ChatID == nil && r.MessageID == nil:
		err = errors.New(errTargetRequired)
	case r.ChatID == nil && r.MessageID != nil:
		err = errors.New(errMessageIDChatIDPair)
	}

	return
}

// EditMessageMedia Редактирование медиа-содержимого сообщения. При успехе для
// обычного сообщения возвращает отредактированное сообщение; для встроенного
// сообщения возвращает пустое значение Message.
func (api *API) EditMessageMedia(req EditMessageMediaRequest) (ret types.Message, err error) {
	const methodName = "editMessageMedia"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}
