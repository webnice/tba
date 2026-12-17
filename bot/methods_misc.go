// Код сгенерирован tools/methodsgen из schema/bot-api.json. НЕ РЕДАКТИРОВАТЬ ВРУЧНУЮ.

package bot

import "github.com/webnice/tba/v11/types"

// SendRichMessageRequest Параметры вызова SendRichMessage.
type SendRichMessageRequest struct {
	// Поле business_connection_id.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// Поле chat_id.
	ChatID *types.ChatID `json:"chat_id,omitempty"`
	// Поле message_thread_id.
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// Поле direct_messages_topic_id.
	DirectMessagesTopicID *int64 `json:"direct_messages_topic_id,omitempty"`
	// Поле ephemeral_message_parameters.
	EphemeralMessageParameters *types.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	// Поле rich_message.
	RichMessage types.InputRichMessage `json:"rich_message"`
	// Поле disable_notification.
	DisableNotification *bool `json:"disable_notification,omitempty"`
	// Поле protect_content.
	ProtectContent *bool `json:"protect_content,omitempty"`
	// Поле allow_paid_broadcast.
	AllowPaidBroadcast *bool `json:"allow_paid_broadcast,omitempty"`
	// Поле message_effect_id.
	MessageEffectID *string `json:"message_effect_id,omitempty"`
	// Поле suggested_post_parameters.
	SuggestedPostParameters *types.SuggestedPostParameters `json:"suggested_post_parameters,omitempty"`
	// Поле reply_parameters.
	ReplyParameters *types.ReplyParameters `json:"reply_parameters,omitempty"`
	// Поле reply_markup.
	ReplyMarkup types.ReplyMarkup `json:"reply_markup,omitempty"`
}

// SendRichMessage Вызов метода Bot API sendRichMessage.
func (api *API) SendRichMessage(req SendRichMessageRequest) (ret types.Message, err error) {
	const methodName = "sendRichMessage"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// SendRichMessageDraftRequest Параметры вызова SendRichMessageDraft.
type SendRichMessageDraftRequest struct {
	// Поле chat_id.
	ChatID int64 `json:"chat_id"`
	// Поле message_thread_id.
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// Поле draft_id.
	DraftID int64 `json:"draft_id"`
	// Поле rich_message.
	RichMessage types.InputRichMessage `json:"rich_message"`
	// Поле can_stop.
	CanStop *bool `json:"can_stop,omitempty"`
	// Поле keep_on_stop.
	KeepOnStop *bool `json:"keep_on_stop,omitempty"`
}

// SendRichMessageDraft Вызов метода Bot API sendRichMessageDraft.
func (api *API) SendRichMessageDraft(req SendRichMessageDraftRequest) (err error) {
	const methodName = "sendRichMessageDraft"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}
