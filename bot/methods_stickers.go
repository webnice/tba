package bot

import (
	"errors"

	"github.com/webnice/tba/v11/types"
)

// GetStickerSetRequest Параметры вызова GetStickerSet.
type GetStickerSetRequest struct {
	// Name Короткое имя набора стикеров.
	Name string `json:"name"`
}

// Validate Проверка обязательных полей запроса.
func (r GetStickerSetRequest) Validate() (err error) {
	const errEmptyName = "параметр name не может быть пустым"

	if r.Name == "" {
		err = errors.New(errEmptyName)
	}

	return
}

// GetStickerSet Получение набора стикеров. При успехе возвращает объект StickerSet.
func (api *API) GetStickerSet(req GetStickerSetRequest) (ret types.StickerSet, err error) {
	const methodName = "getStickerSet"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// GetCustomEmojiStickersRequest Параметры вызова GetCustomEmojiStickers.
type GetCustomEmojiStickersRequest struct {
	// CustomEmojiIDs Список идентификаторов пользовательских эмодзи.
	CustomEmojiIDs []string `json:"custom_emoji_ids"`
}

// GetCustomEmojiStickers Получение информации о пользовательских эмодзи.
func (api *API) GetCustomEmojiStickers(req GetCustomEmojiStickersRequest) (ret []types.Sticker, err error) {
	const methodName = "getCustomEmojiStickers"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// CreateNewStickerSetRequest Параметры вызова CreateNewStickerSet.
type CreateNewStickerSetRequest struct {
	// UserID Идентификатор пользователя, владельца набора.
	UserID int64 `json:"user_id"`
	// Name Короткое имя набора стикеров.
	Name string `json:"name"`
	// Title Название набора стикеров.
	Title string `json:"title"`
	// Stickers Список добавляемых стикеров; файлы передаются содержимым.
	Stickers []types.InputSticker `json:"stickers"`
	// StickerType Тип стикеров набора; по умолчанию regular.
	StickerType *string `json:"sticker_type,omitempty"`
	// NeedsRepainting Передаётся True, если стикеры набора должны перекрашиваться.
	NeedsRepainting *bool `json:"needs_repainting,omitempty"`
}

// Validate Проверка обязательных полей запроса.
func (r CreateNewStickerSetRequest) Validate() (err error) {
	const errEmptyName = "параметр name не может быть пустым"
	const errEmptyTitle = "параметр title не может быть пустым"

	switch {
	case r.Name == "":
		err = errors.New(errEmptyName)
	case r.Title == "":
		err = errors.New(errEmptyTitle)
	}

	return
}

// CreateNewStickerSet Создание нового набора стикеров, принадлежащего пользователю.
func (api *API) CreateNewStickerSet(req CreateNewStickerSetRequest) (err error) {
	const methodName = "createNewStickerSet"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// AddStickerToSetRequest Параметры вызова AddStickerToSet.
type AddStickerToSetRequest struct {
	// UserID Идентификатор владельца набора стикеров.
	UserID int64 `json:"user_id"`
	// Name Короткое имя набора стикеров.
	Name string `json:"name"`
	// Sticker Добавляемый стикер; файл передаётся содержимым.
	Sticker types.InputSticker `json:"sticker"`
}

// Validate Проверка обязательных полей запроса.
func (r AddStickerToSetRequest) Validate() (err error) {
	const errEmptyName = "параметр name не может быть пустым"

	if r.Name == "" {
		err = errors.New(errEmptyName)
	}

	return
}

// AddStickerToSet Добавление стикера в существующий набор пользователя.
func (api *API) AddStickerToSet(req AddStickerToSetRequest) (err error) {
	const methodName = "addStickerToSet"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// DeleteStickerFromSetRequest Параметры вызова DeleteStickerFromSet.
type DeleteStickerFromSetRequest struct {
	// Sticker Идентификатор стикера.
	Sticker string `json:"sticker"`
}

// DeleteStickerFromSet Удаление стикера из набора, созданного ботом.
func (api *API) DeleteStickerFromSet(req DeleteStickerFromSetRequest) (err error) {
	const methodName = "deleteStickerFromSet"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// DeleteStickerSetRequest Параметры вызова DeleteStickerSet.
type DeleteStickerSetRequest struct {
	// Name Короткое имя набора стикеров.
	Name string `json:"name"`
}

// DeleteStickerSet Удаление набора стикеров, созданного ботом.
func (api *API) DeleteStickerSet(req DeleteStickerSetRequest) (err error) {
	const methodName = "deleteStickerSet"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// ReplaceStickerInSetRequest Параметры вызова ReplaceStickerInSet.
type ReplaceStickerInSetRequest struct {
	// UserID Идентификатор владельца набора стикеров.
	UserID int64 `json:"user_id"`
	// Name Короткое имя набора стикеров.
	Name string `json:"name"`
	// OldSticker Идентификатор заменяемого стикера.
	OldSticker string `json:"old_sticker"`
	// Sticker Новый стикер; файл передаётся содержимым.
	Sticker types.InputSticker `json:"sticker"`
}

// ReplaceStickerInSet Замена существующего стикера в наборе пользователя.
func (api *API) ReplaceStickerInSet(req ReplaceStickerInSetRequest) (err error) {
	const methodName = "replaceStickerInSet"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetStickerPositionInSetRequest Параметры вызова SetStickerPositionInSet.
type SetStickerPositionInSetRequest struct {
	// Sticker Идентификатор стикера.
	Sticker string `json:"sticker"`
	// Position Новая позиция стикера в наборе, начиная с нуля.
	Position int64 `json:"position"`
}

// SetStickerPositionInSet Перемещение стикера в наборе на новую позицию.
func (api *API) SetStickerPositionInSet(req SetStickerPositionInSetRequest) (err error) {
	const methodName = "setStickerPositionInSet"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetStickerEmojiListRequest Параметры вызова SetStickerEmojiList.
type SetStickerEmojiListRequest struct {
	// Sticker Идентификатор стикера.
	Sticker string `json:"sticker"`
	// EmojiList Список эмодзи, связанных со стикером.
	EmojiList []string `json:"emoji_list"`
}

// SetStickerEmojiList Изменение списка эмодзи, связанных со стикером.
func (api *API) SetStickerEmojiList(req SetStickerEmojiListRequest) (err error) {
	const methodName = "setStickerEmojiList"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetStickerKeywordsRequest Параметры вызова SetStickerKeywords.
type SetStickerKeywordsRequest struct {
	// Sticker Идентификатор стикера.
	Sticker string `json:"sticker"`
	// Keywords Список ключевых слов поиска, связанных со стикером.
	Keywords []string `json:"keywords,omitempty"`
}

// SetStickerKeywords Изменение ключевых слов поиска стикера.
func (api *API) SetStickerKeywords(req SetStickerKeywordsRequest) (err error) {
	const methodName = "setStickerKeywords"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetStickerMaskPositionRequest Параметры вызова SetStickerMaskPosition.
type SetStickerMaskPositionRequest struct {
	// Sticker Идентификатор стикера.
	Sticker string `json:"sticker"`
	// MaskPosition Позиция маски; отсутствие — удаление позиции маски.
	MaskPosition *types.MaskPosition `json:"mask_position,omitempty"`
}

// SetStickerMaskPosition Изменение позиции маски стикера.
func (api *API) SetStickerMaskPosition(req SetStickerMaskPositionRequest) (err error) {
	const methodName = "setStickerMaskPosition"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetStickerSetThumbnailRequest Параметры вызова SetStickerSetThumbnail.
type SetStickerSetThumbnailRequest struct {
	// Name Короткое имя набора стикеров.
	Name string `json:"name"`
	// UserID Идентификатор владельца набора стикеров.
	UserID int64 `json:"user_id"`
	// Thumbnail Файл миниатюры; передаётся содержимым.
	Thumbnail *types.File `json:"thumbnail,omitempty"`
	// Format Формат стикеров набора.
	Format string `json:"format"`
}

// SetStickerSetThumbnail Установка миниатюры набора стикеров.
func (api *API) SetStickerSetThumbnail(req SetStickerSetThumbnailRequest) (err error) {
	const methodName = "setStickerSetThumbnail"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetCustomEmojiStickerSetThumbnailRequest Параметры вызова SetCustomEmojiStickerSetThumbnail.
type SetCustomEmojiStickerSetThumbnailRequest struct {
	// Name Короткое имя набора стикеров.
	Name string `json:"name"`
	// CustomEmojiID Идентификатор пользовательского эмодзи миниатюры.
	CustomEmojiID *string `json:"custom_emoji_id,omitempty"`
}

// SetCustomEmojiStickerSetThumbnail Установка миниатюры набора пользовательских эмодзи.
func (api *API) SetCustomEmojiStickerSetThumbnail(req SetCustomEmojiStickerSetThumbnailRequest) (err error) {
	const methodName = "setCustomEmojiStickerSetThumbnail"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetStickerSetTitleRequest Параметры вызова SetStickerSetTitle.
type SetStickerSetTitleRequest struct {
	// Name Короткое имя набора стикеров.
	Name string `json:"name"`
	// Title Название набора стикеров.
	Title string `json:"title"`
}

// SetStickerSetTitle Изменение названия набора стикеров, созданного ботом.
func (api *API) SetStickerSetTitle(req SetStickerSetTitleRequest) (err error) {
	const methodName = "setStickerSetTitle"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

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
