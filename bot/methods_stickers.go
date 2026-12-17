// Код сгенерирован tools/methodsgen из schema/bot-api.json. НЕ РЕДАКТИРОВАТЬ ВРУЧНУЮ.

package bot

import (
	"fmt"

	"github.com/webnice/tba/v11/types"
)

// DeleteStickerFromSetRequest Параметры вызова DeleteStickerFromSet.
type DeleteStickerFromSetRequest struct {
	// Поле sticker.
	Sticker string `json:"sticker"`
}

// Validate Проверка обязательных полей запроса DeleteStickerFromSetRequest.
func (r DeleteStickerFromSetRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.Sticker == "" {
		err = fmt.Errorf(errRequiredField, "sticker")
		return
	}
	return
}

// DeleteStickerFromSet Вызов метода Bot API deleteStickerFromSet.
func (api *API) DeleteStickerFromSet(req DeleteStickerFromSetRequest) (err error) {
	const methodName = "deleteStickerFromSet"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// DeleteStickerSetRequest Параметры вызова DeleteStickerSet.
type DeleteStickerSetRequest struct {
	// Поле name.
	Name string `json:"name"`
}

// Validate Проверка обязательных полей запроса DeleteStickerSetRequest.
func (r DeleteStickerSetRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.Name == "" {
		err = fmt.Errorf(errRequiredField, "name")
		return
	}
	return
}

// DeleteStickerSet Вызов метода Bot API deleteStickerSet.
func (api *API) DeleteStickerSet(req DeleteStickerSetRequest) (err error) {
	const methodName = "deleteStickerSet"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// GetCustomEmojiStickersRequest Параметры вызова GetCustomEmojiStickers.
type GetCustomEmojiStickersRequest struct {
	// Поле custom_emoji_ids.
	CustomEmojiIDs []string `json:"custom_emoji_ids"`
}

// GetCustomEmojiStickers Вызов метода Bot API getCustomEmojiStickers.
func (api *API) GetCustomEmojiStickers(req GetCustomEmojiStickersRequest) (ret []types.Sticker, err error) {
	const methodName = "getCustomEmojiStickers"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// GetStickerSetRequest Параметры вызова GetStickerSet.
type GetStickerSetRequest struct {
	// Поле name.
	Name string `json:"name"`
}

// Validate Проверка обязательных полей запроса GetStickerSetRequest.
func (r GetStickerSetRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.Name == "" {
		err = fmt.Errorf(errRequiredField, "name")
		return
	}
	return
}

// GetStickerSet Вызов метода Bot API getStickerSet.
func (api *API) GetStickerSet(req GetStickerSetRequest) (ret types.StickerSet, err error) {
	const methodName = "getStickerSet"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// SetStickerEmojiListRequest Параметры вызова SetStickerEmojiList.
type SetStickerEmojiListRequest struct {
	// Поле sticker.
	Sticker string `json:"sticker"`
	// Поле emoji_list.
	EmojiList []string `json:"emoji_list"`
}

// Validate Проверка обязательных полей запроса SetStickerEmojiListRequest.
func (r SetStickerEmojiListRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.Sticker == "" {
		err = fmt.Errorf(errRequiredField, "sticker")
		return
	}
	return
}

// SetStickerEmojiList Вызов метода Bot API setStickerEmojiList.
func (api *API) SetStickerEmojiList(req SetStickerEmojiListRequest) (err error) {
	const methodName = "setStickerEmojiList"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetStickerKeywordsRequest Параметры вызова SetStickerKeywords.
type SetStickerKeywordsRequest struct {
	// Поле sticker.
	Sticker string `json:"sticker"`
	// Поле keywords.
	Keywords []string `json:"keywords,omitempty"`
}

// Validate Проверка обязательных полей запроса SetStickerKeywordsRequest.
func (r SetStickerKeywordsRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.Sticker == "" {
		err = fmt.Errorf(errRequiredField, "sticker")
		return
	}
	return
}

// SetStickerKeywords Вызов метода Bot API setStickerKeywords.
func (api *API) SetStickerKeywords(req SetStickerKeywordsRequest) (err error) {
	const methodName = "setStickerKeywords"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetStickerMaskPositionRequest Параметры вызова SetStickerMaskPosition.
type SetStickerMaskPositionRequest struct {
	// Поле sticker.
	Sticker string `json:"sticker"`
	// Поле mask_position.
	MaskPosition *types.MaskPosition `json:"mask_position,omitempty"`
}

// Validate Проверка обязательных полей запроса SetStickerMaskPositionRequest.
func (r SetStickerMaskPositionRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.Sticker == "" {
		err = fmt.Errorf(errRequiredField, "sticker")
		return
	}
	return
}

// SetStickerMaskPosition Вызов метода Bot API setStickerMaskPosition.
func (api *API) SetStickerMaskPosition(req SetStickerMaskPositionRequest) (err error) {
	const methodName = "setStickerMaskPosition"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetStickerPositionInSetRequest Параметры вызова SetStickerPositionInSet.
type SetStickerPositionInSetRequest struct {
	// Поле sticker.
	Sticker string `json:"sticker"`
	// Поле position.
	Position int64 `json:"position"`
}

// Validate Проверка обязательных полей запроса SetStickerPositionInSetRequest.
func (r SetStickerPositionInSetRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.Sticker == "" {
		err = fmt.Errorf(errRequiredField, "sticker")
		return
	}
	return
}

// SetStickerPositionInSet Вызов метода Bot API setStickerPositionInSet.
func (api *API) SetStickerPositionInSet(req SetStickerPositionInSetRequest) (err error) {
	const methodName = "setStickerPositionInSet"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetStickerSetTitleRequest Параметры вызова SetStickerSetTitle.
type SetStickerSetTitleRequest struct {
	// Поле name.
	Name string `json:"name"`
	// Поле title.
	Title string `json:"title"`
}

// Validate Проверка обязательных полей запроса SetStickerSetTitleRequest.
func (r SetStickerSetTitleRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.Name == "" {
		err = fmt.Errorf(errRequiredField, "name")
		return
	}
	if r.Title == "" {
		err = fmt.Errorf(errRequiredField, "title")
		return
	}
	return
}

// SetStickerSetTitle Вызов метода Bot API setStickerSetTitle.
func (api *API) SetStickerSetTitle(req SetStickerSetTitleRequest) (err error) {
	const methodName = "setStickerSetTitle"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// UploadStickerFileRequest Параметры вызова UploadStickerFile.
type UploadStickerFileRequest struct {
	// Поле user_id.
	UserID int64 `json:"user_id"`
	// Поле sticker.
	Sticker types.File `json:"sticker"`
	// Поле sticker_format.
	StickerFormat string `json:"sticker_format"`
}

// Validate Проверка обязательных полей запроса UploadStickerFileRequest.
func (r UploadStickerFileRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.StickerFormat == "" {
		err = fmt.Errorf(errRequiredField, "sticker_format")
		return
	}
	return
}

// UploadStickerFile Вызов метода Bot API uploadStickerFile.
func (api *API) UploadStickerFile(req UploadStickerFileRequest) (ret types.File, err error) {
	const methodName = "uploadStickerFile"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}
