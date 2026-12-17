package bot

import (
	"github.com/webnice/tba/v11/types"
)

// Методы с загрузкой файлов: пишутся вручную, исключены из генерации.

// CreateNewStickerSetRequest Параметры вызова CreateNewStickerSet.
type CreateNewStickerSetRequest struct {
	// UserID Идентификатор пользователя, от имени которого создаётся набор.
	UserID int64 `json:"user_id"`
	// Name Короткое имя набора, используемое в ссылках; строчные латинские
	// буквы, цифры и подчёркивания, должно заканчиваться на _by_<имя_бота>.
	Name string `json:"name"`
	// Title Название набора стикеров.
	Title string `json:"title"`
	// Stickers Список от 1 до 50 стикеров, добавляемых в набор.
	Stickers []types.InputSticker `json:"stickers"`
	// StickerType Тип стикеров в наборе: regular, mask или custom_emoji.
	StickerType *string `json:"sticker_type,omitempty"`
	// NeedsRepainting Передача True, если в наборе нужно перекрасить символы
	// белого цвета в цвет заливки при использовании.
	NeedsRepainting *bool `json:"needs_repainting,omitempty"`
	// Cover Файл обложки набора стикеров.
	Cover *types.File `json:"cover,omitempty"`
}

// CreateNewStickerSet Создание нового набора стикеров от имени пользователя.
func (api *API) CreateNewStickerSet(req CreateNewStickerSetRequest) (err error) {
	const methodName = "createNewStickerSet"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// AddStickerToSetRequest Параметры вызова AddStickerToSet.
type AddStickerToSetRequest struct {
	// UserID Идентификатор пользователя, от имени которого изменяется набор.
	UserID int64 `json:"user_id"`
	// Name Короткое имя существующего набора.
	Name string `json:"name"`
	// Sticker Добавляемый стикер.
	Sticker types.InputSticker `json:"sticker"`
}

// AddStickerToSet Добавление нового стикера в существующий набор.
func (api *API) AddStickerToSet(req AddStickerToSetRequest) (err error) {
	const methodName = "addStickerToSet"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// ReplaceStickerInSetRequest Параметры вызова ReplaceStickerInSet.
type ReplaceStickerInSetRequest struct {
	// UserID Идентификатор пользователя, от имени которого изменяется набор.
	UserID int64 `json:"user_id"`
	// Name Короткое имя существующего набора.
	Name string `json:"name"`
	// OldSticker Идентификатор файла заменяемого стикера.
	OldSticker string `json:"old_sticker"`
	// Sticker Новый стикер.
	Sticker types.InputSticker `json:"sticker"`
}

// ReplaceStickerInSet Замена стикера в существующем наборе.
func (api *API) ReplaceStickerInSet(req ReplaceStickerInSetRequest) (err error) {
	const methodName = "replaceStickerInSet"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetStickerSetThumbnailRequest Параметры вызова SetStickerSetThumbnail.
type SetStickerSetThumbnailRequest struct {
	// Name Короткое имя существующего набора.
	Name string `json:"name"`
	// UserID Идентификатор пользователя, от имени которого изменяется набор.
	UserID int64 `json:"user_id"`
	// Thumbnail Файл миниатюры набора.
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

// SetCustomEmojiStickerSetThumbnailRequest Параметры вызова
// SetCustomEmojiStickerSetThumbnail.
type SetCustomEmojiStickerSetThumbnailRequest struct {
	// Name Короткое имя существующего набора.
	Name string `json:"name"`
	// CustomEmojiID Идентификатор пользовательского эмодзи миниатюры.
	CustomEmojiID string `json:"custom_emoji_id"`
}

// SetCustomEmojiStickerSetThumbnail Установка миниатюры набора
// пользовательских эмодзи.
func (api *API) SetCustomEmojiStickerSetThumbnail(req SetCustomEmojiStickerSetThumbnailRequest) (err error) {
	const methodName = "setCustomEmojiStickerSetThumbnail"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}
