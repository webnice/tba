// Код сгенерирован tools/methodsgen из schema/bot-api.json. НЕ РЕДАКТИРОВАТЬ ВРУЧНУЮ.

package bot

import (
	"fmt"

	"github.com/webnice/tba/v11/types"
)

// ApproveSuggestedPostRequest Параметры вызова ApproveSuggestedPost.
type ApproveSuggestedPostRequest struct {
	// Поле chat_id.
	ChatID int64 `json:"chat_id"`
	// Поле message_id.
	MessageID int64 `json:"message_id"`
	// Поле send_date.
	SendDate *int64 `json:"send_date,omitempty"`
}

// ApproveSuggestedPost Вызов метода Bot API approveSuggestedPost.
func (api *API) ApproveSuggestedPost(req ApproveSuggestedPostRequest) (err error) {
	const methodName = "approveSuggestedPost"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// DeclineSuggestedPostRequest Параметры вызова DeclineSuggestedPost.
type DeclineSuggestedPostRequest struct {
	// Поле chat_id.
	ChatID int64 `json:"chat_id"`
	// Поле message_id.
	MessageID int64 `json:"message_id"`
	// Поле comment.
	Comment *string `json:"comment,omitempty"`
}

// DeclineSuggestedPost Вызов метода Bot API declineSuggestedPost.
func (api *API) DeclineSuggestedPost(req DeclineSuggestedPostRequest) (err error) {
	const methodName = "declineSuggestedPost"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// DeleteAllMessageReactionsRequest Параметры вызова DeleteAllMessageReactions.
type DeleteAllMessageReactionsRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле user_id.
	UserID *int64 `json:"user_id,omitempty"`
	// Поле actor_chat_id.
	ActorChatID *int64 `json:"actor_chat_id,omitempty"`
}

// DeleteAllMessageReactions Вызов метода Bot API deleteAllMessageReactions.
func (api *API) DeleteAllMessageReactions(req DeleteAllMessageReactionsRequest) (err error) {
	const methodName = "deleteAllMessageReactions"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// DeleteEphemeralMessageRequest Параметры вызова DeleteEphemeralMessage.
type DeleteEphemeralMessageRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле receiver_user_id.
	ReceiverUserID int64 `json:"receiver_user_id"`
	// Поле ephemeral_message_id.
	EphemeralMessageID int64 `json:"ephemeral_message_id"`
}

// DeleteEphemeralMessage Вызов метода Bot API deleteEphemeralMessage.
func (api *API) DeleteEphemeralMessage(req DeleteEphemeralMessageRequest) (err error) {
	const methodName = "deleteEphemeralMessage"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// DeleteMessageReactionRequest Параметры вызова DeleteMessageReaction.
type DeleteMessageReactionRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле message_id.
	MessageID int64 `json:"message_id"`
	// Поле user_id.
	UserID *int64 `json:"user_id,omitempty"`
	// Поле actor_chat_id.
	ActorChatID *int64 `json:"actor_chat_id,omitempty"`
}

// DeleteMessageReaction Вызов метода Bot API deleteMessageReaction.
func (api *API) DeleteMessageReaction(req DeleteMessageReactionRequest) (err error) {
	const methodName = "deleteMessageReaction"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// EditEphemeralMessageCaptionRequest Параметры вызова EditEphemeralMessageCaption.
type EditEphemeralMessageCaptionRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле receiver_user_id.
	ReceiverUserID int64 `json:"receiver_user_id"`
	// Поле ephemeral_message_id.
	EphemeralMessageID int64 `json:"ephemeral_message_id"`
	// Поле caption.
	Caption *string `json:"caption,omitempty"`
	// Поле parse_mode.
	ParseMode *string `json:"parse_mode,omitempty"`
	// Поле caption_entities.
	CaptionEntities []types.MessageEntity `json:"caption_entities,omitempty"`
	// Поле show_caption_above_media.
	ShowCaptionAboveMedia *bool `json:"show_caption_above_media,omitempty"`
	// Поле reply_markup.
	ReplyMarkup *types.InlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

// EditEphemeralMessageCaption Вызов метода Bot API editEphemeralMessageCaption.
func (api *API) EditEphemeralMessageCaption(req EditEphemeralMessageCaptionRequest) (err error) {
	const methodName = "editEphemeralMessageCaption"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// EditEphemeralMessageMediaRequest Параметры вызова EditEphemeralMessageMedia.
type EditEphemeralMessageMediaRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле receiver_user_id.
	ReceiverUserID int64 `json:"receiver_user_id"`
	// Поле ephemeral_message_id.
	EphemeralMessageID int64 `json:"ephemeral_message_id"`
	// Поле media.
	Media types.InputMedia `json:"media"`
	// Поле reply_markup.
	ReplyMarkup *types.InlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

// EditEphemeralMessageMedia Вызов метода Bot API editEphemeralMessageMedia.
func (api *API) EditEphemeralMessageMedia(req EditEphemeralMessageMediaRequest) (err error) {
	const methodName = "editEphemeralMessageMedia"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// EditEphemeralMessageReplyMarkupRequest Параметры вызова EditEphemeralMessageReplyMarkup.
type EditEphemeralMessageReplyMarkupRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле receiver_user_id.
	ReceiverUserID int64 `json:"receiver_user_id"`
	// Поле ephemeral_message_id.
	EphemeralMessageID int64 `json:"ephemeral_message_id"`
	// Поле reply_markup.
	ReplyMarkup *types.InlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

// EditEphemeralMessageReplyMarkup Вызов метода Bot API editEphemeralMessageReplyMarkup.
func (api *API) EditEphemeralMessageReplyMarkup(req EditEphemeralMessageReplyMarkupRequest) (err error) {
	const methodName = "editEphemeralMessageReplyMarkup"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// EditEphemeralMessageTextRequest Параметры вызова EditEphemeralMessageText.
type EditEphemeralMessageTextRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле receiver_user_id.
	ReceiverUserID int64 `json:"receiver_user_id"`
	// Поле ephemeral_message_id.
	EphemeralMessageID int64 `json:"ephemeral_message_id"`
	// Поле text.
	Text *string `json:"text,omitempty"`
	// Поле parse_mode.
	ParseMode *string `json:"parse_mode,omitempty"`
	// Поле entities.
	Entities []types.MessageEntity `json:"entities,omitempty"`
	// Поле rich_message.
	RichMessage *types.InputRichMessage `json:"rich_message,omitempty"`
	// Поле link_preview_options.
	LinkPreviewOptions *types.LinkPreviewOptions `json:"link_preview_options,omitempty"`
	// Поле reply_markup.
	ReplyMarkup *types.InlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

// EditEphemeralMessageText Вызов метода Bot API editEphemeralMessageText.
func (api *API) EditEphemeralMessageText(req EditEphemeralMessageTextRequest) (err error) {
	const methodName = "editEphemeralMessageText"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// EditMessageChecklistRequest Параметры вызова EditMessageChecklist.
type EditMessageChecklistRequest struct {
	// Поле business_connection_id.
	BusinessConnectionID string `json:"business_connection_id"`
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле message_id.
	MessageID int64 `json:"message_id"`
	// Поле checklist.
	Checklist types.InputChecklist `json:"checklist"`
	// Поле reply_markup.
	ReplyMarkup *types.InlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

// Validate Проверка обязательных полей запроса EditMessageChecklistRequest.
func (r EditMessageChecklistRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.BusinessConnectionID == "" {
		err = fmt.Errorf(errRequiredField, "business_connection_id")
		return
	}
	return
}

// EditMessageChecklist Вызов метода Bot API editMessageChecklist.
func (api *API) EditMessageChecklist(req EditMessageChecklistRequest) (ret types.Message, err error) {
	const methodName = "editMessageChecklist"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// EditMessageMediaRequest Параметры вызова EditMessageMedia.
type EditMessageMediaRequest struct {
	// Поле business_connection_id.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// Поле chat_id.
	ChatID *types.ChatID `json:"chat_id,omitempty"`
	// Поле message_id.
	MessageID *int64 `json:"message_id,omitempty"`
	// Поле inline_message_id.
	InlineMessageID *string `json:"inline_message_id,omitempty"`
	// Поле media.
	Media types.InputMedia `json:"media"`
	// Поле reply_markup.
	ReplyMarkup *types.InlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

// EditMessageMedia Вызов метода Bot API editMessageMedia.
func (api *API) EditMessageMedia(req EditMessageMediaRequest) (ret types.Message, err error) {
	const methodName = "editMessageMedia"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// EditMessageWidgetDataRequest Параметры вызова EditMessageWidgetData.
type EditMessageWidgetDataRequest struct {
	// Поле chat_id.
	ChatID *types.ChatID `json:"chat_id,omitempty"`
	// Поле message_id.
	MessageID *int64 `json:"message_id,omitempty"`
	// Поле inline_message_id.
	InlineMessageID *string `json:"inline_message_id,omitempty"`
	// Поле public_data.
	PublicData *string `json:"public_data,omitempty"`
	// Поле chat_data.
	ChatData *string `json:"chat_data,omitempty"`
}

// EditMessageWidgetData Вызов метода Bot API editMessageWidgetData.
func (api *API) EditMessageWidgetData(req EditMessageWidgetDataRequest) (err error) {
	const methodName = "editMessageWidgetData"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// EditSharedWidgetDataRequest Параметры вызова EditSharedWidgetData.
type EditSharedWidgetDataRequest struct {
	// Поле widget_id.
	WidgetID string `json:"widget_id"`
	// Поле public_data.
	PublicData string `json:"public_data"`
	// Поле cache_time.
	CacheTime *int64 `json:"cache_time,omitempty"`
}

// Validate Проверка обязательных полей запроса EditSharedWidgetDataRequest.
func (r EditSharedWidgetDataRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.WidgetID == "" {
		err = fmt.Errorf(errRequiredField, "widget_id")
		return
	}
	if r.PublicData == "" {
		err = fmt.Errorf(errRequiredField, "public_data")
		return
	}
	return
}

// EditSharedWidgetData Вызов метода Bot API editSharedWidgetData.
func (api *API) EditSharedWidgetData(req EditSharedWidgetDataRequest) (err error) {
	const methodName = "editSharedWidgetData"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// StopPollRequest Параметры вызова StopPoll.
type StopPollRequest struct {
	// Поле business_connection_id.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле message_id.
	MessageID int64 `json:"message_id"`
	// Поле reply_markup.
	ReplyMarkup *types.InlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

// StopPoll Вызов метода Bot API stopPoll.
func (api *API) StopPoll(req StopPollRequest) (ret types.Poll, err error) {
	const methodName = "stopPoll"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}
