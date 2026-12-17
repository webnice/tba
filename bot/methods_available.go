// Код сгенерирован tools/methodsgen из schema/bot-api.json. НЕ РЕДАКТИРОВАТЬ ВРУЧНУЮ.

package bot

import (
	"encoding/json"
	"fmt"

	"github.com/webnice/tba/v11/types"
)

// AnswerCallbackQueryRequest Параметры вызова AnswerCallbackQuery.
type AnswerCallbackQueryRequest struct {
	// Поле callback_query_id.
	CallbackQueryID string `json:"callback_query_id"`
	// Поле text.
	Text *string `json:"text,omitempty"`
	// Поле show_alert.
	ShowAlert *bool `json:"show_alert,omitempty"`
	// Поле url.
	URL *string `json:"url,omitempty"`
	// Поле cache_time.
	CacheTime *int64 `json:"cache_time,omitempty"`
}

// Validate Проверка обязательных полей запроса AnswerCallbackQueryRequest.
func (r AnswerCallbackQueryRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.CallbackQueryID == "" {
		err = fmt.Errorf(errRequiredField, "callback_query_id")
		return
	}
	return
}

// AnswerCallbackQuery Вызов метода Bot API answerCallbackQuery.
func (api *API) AnswerCallbackQuery(req AnswerCallbackQueryRequest) (err error) {
	const methodName = "answerCallbackQuery"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// AnswerChatJoinRequestQueryRequest Параметры вызова AnswerChatJoinRequestQuery.
type AnswerChatJoinRequestQueryRequest struct {
	// Поле chat_join_request_query_id.
	ChatJoinRequestQueryID string `json:"chat_join_request_query_id"`
	// Поле result.
	Result string `json:"result"`
}

// Validate Проверка обязательных полей запроса AnswerChatJoinRequestQueryRequest.
func (r AnswerChatJoinRequestQueryRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.ChatJoinRequestQueryID == "" {
		err = fmt.Errorf(errRequiredField, "chat_join_request_query_id")
		return
	}
	if r.Result == "" {
		err = fmt.Errorf(errRequiredField, "result")
		return
	}
	return
}

// AnswerChatJoinRequestQuery Вызов метода Bot API answerChatJoinRequestQuery.
func (api *API) AnswerChatJoinRequestQuery(req AnswerChatJoinRequestQueryRequest) (err error) {
	const methodName = "answerChatJoinRequestQuery"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// AnswerGuestQueryRequest Параметры вызова AnswerGuestQuery.
type AnswerGuestQueryRequest struct {
	// Поле guest_query_id.
	GuestQueryID string `json:"guest_query_id"`
	// Поле result.
	Result types.InlineQueryResult `json:"result"`
}

// Validate Проверка обязательных полей запроса AnswerGuestQueryRequest.
func (r AnswerGuestQueryRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.GuestQueryID == "" {
		err = fmt.Errorf(errRequiredField, "guest_query_id")
		return
	}
	return
}

// AnswerGuestQuery Вызов метода Bot API answerGuestQuery.
func (api *API) AnswerGuestQuery(req AnswerGuestQueryRequest) (ret types.SentGuestMessage, err error) {
	const methodName = "answerGuestQuery"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// AnswerWebAppQueryRequest Параметры вызова AnswerWebAppQuery.
type AnswerWebAppQueryRequest struct {
	// Поле web_app_query_id.
	WebAppQueryID string `json:"web_app_query_id"`
	// Поле result.
	Result types.InlineQueryResult `json:"result"`
}

// Validate Проверка обязательных полей запроса AnswerWebAppQueryRequest.
func (r AnswerWebAppQueryRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.WebAppQueryID == "" {
		err = fmt.Errorf(errRequiredField, "web_app_query_id")
		return
	}
	return
}

// AnswerWebAppQuery Вызов метода Bot API answerWebAppQuery.
func (api *API) AnswerWebAppQuery(req AnswerWebAppQueryRequest) (ret types.SentWebAppMessage, err error) {
	const methodName = "answerWebAppQuery"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// AnswerWidgetQueryRequest Параметры вызова AnswerWidgetQuery.
type AnswerWidgetQueryRequest struct {
	// Поле widget_query_id.
	WidgetQueryID string `json:"widget_query_id"`
	// Поле data.
	Data *string `json:"data,omitempty"`
}

// Validate Проверка обязательных полей запроса AnswerWidgetQueryRequest.
func (r AnswerWidgetQueryRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.WidgetQueryID == "" {
		err = fmt.Errorf(errRequiredField, "widget_query_id")
		return
	}
	return
}

// AnswerWidgetQuery Вызов метода Bot API answerWidgetQuery.
func (api *API) AnswerWidgetQuery(req AnswerWidgetQueryRequest) (err error) {
	const methodName = "answerWidgetQuery"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// ApproveChatJoinRequestRequest Параметры вызова ApproveChatJoinRequest.
type ApproveChatJoinRequestRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле user_id.
	UserID int64 `json:"user_id"`
}

// ApproveChatJoinRequest Вызов метода Bot API approveChatJoinRequest.
func (api *API) ApproveChatJoinRequest(req ApproveChatJoinRequestRequest) (err error) {
	const methodName = "approveChatJoinRequest"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// BanChatMemberRequest Параметры вызова BanChatMember.
type BanChatMemberRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле user_id.
	UserID int64 `json:"user_id"`
	// Поле until_date.
	UntilDate *types.Time `json:"until_date,omitempty"`
	// Поле revoke_messages.
	RevokeMessages *bool `json:"revoke_messages,omitempty"`
}

// BanChatMember Вызов метода Bot API banChatMember.
func (api *API) BanChatMember(req BanChatMemberRequest) (err error) {
	const methodName = "banChatMember"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// BanChatSenderChatRequest Параметры вызова BanChatSenderChat.
type BanChatSenderChatRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле sender_chat_id.
	SenderChatID int64 `json:"sender_chat_id"`
}

// BanChatSenderChat Вызов метода Bot API banChatSenderChat.
func (api *API) BanChatSenderChat(req BanChatSenderChatRequest) (err error) {
	const methodName = "banChatSenderChat"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// CheckBusinessAccountUsernameRequest Параметры вызова CheckBusinessAccountUsername.
type CheckBusinessAccountUsernameRequest struct {
	// Поле business_connection_id.
	BusinessConnectionID string `json:"business_connection_id"`
	// Поле username.
	Username string `json:"username"`
}

// Validate Проверка обязательных полей запроса CheckBusinessAccountUsernameRequest.
func (r CheckBusinessAccountUsernameRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.BusinessConnectionID == "" {
		err = fmt.Errorf(errRequiredField, "business_connection_id")
		return
	}
	if r.Username == "" {
		err = fmt.Errorf(errRequiredField, "username")
		return
	}
	return
}

// CheckBusinessAccountUsername Вызов метода Bot API checkBusinessAccountUsername.
func (api *API) CheckBusinessAccountUsername(req CheckBusinessAccountUsernameRequest) (ret bool, err error) {
	const methodName = "checkBusinessAccountUsername"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// CloseForumTopicRequest Параметры вызова CloseForumTopic.
type CloseForumTopicRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле message_thread_id.
	MessageThreadID int64 `json:"message_thread_id"`
}

// CloseForumTopic Вызов метода Bot API closeForumTopic.
func (api *API) CloseForumTopic(req CloseForumTopicRequest) (err error) {
	const methodName = "closeForumTopic"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// CloseGeneralForumTopicRequest Параметры вызова CloseGeneralForumTopic.
type CloseGeneralForumTopicRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
}

// CloseGeneralForumTopic Вызов метода Bot API closeGeneralForumTopic.
func (api *API) CloseGeneralForumTopic(req CloseGeneralForumTopicRequest) (err error) {
	const methodName = "closeGeneralForumTopic"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// ConvertGiftToStarsRequest Параметры вызова ConvertGiftToStars.
type ConvertGiftToStarsRequest struct {
	// Поле business_connection_id.
	BusinessConnectionID string `json:"business_connection_id"`
	// Поле owned_gift_id.
	OwnedGiftID string `json:"owned_gift_id"`
}

// Validate Проверка обязательных полей запроса ConvertGiftToStarsRequest.
func (r ConvertGiftToStarsRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.BusinessConnectionID == "" {
		err = fmt.Errorf(errRequiredField, "business_connection_id")
		return
	}
	if r.OwnedGiftID == "" {
		err = fmt.Errorf(errRequiredField, "owned_gift_id")
		return
	}
	return
}

// ConvertGiftToStars Вызов метода Bot API convertGiftToStars.
func (api *API) ConvertGiftToStars(req ConvertGiftToStarsRequest) (err error) {
	const methodName = "convertGiftToStars"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// CreateChatInviteLinkRequest Параметры вызова CreateChatInviteLink.
type CreateChatInviteLinkRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле name.
	Name *string `json:"name,omitempty"`
	// Поле expire_date.
	ExpireDate *types.Time `json:"expire_date,omitempty"`
	// Поле member_limit.
	MemberLimit *int64 `json:"member_limit,omitempty"`
	// Поле creates_join_request.
	CreatesJoinRequest *bool `json:"creates_join_request,omitempty"`
}

// CreateChatInviteLink Вызов метода Bot API createChatInviteLink.
func (api *API) CreateChatInviteLink(req CreateChatInviteLinkRequest) (ret types.ChatInviteLink, err error) {
	const methodName = "createChatInviteLink"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// CreateChatSubscriptionInviteLinkRequest Параметры вызова CreateChatSubscriptionInviteLink.
type CreateChatSubscriptionInviteLinkRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле name.
	Name *string `json:"name,omitempty"`
	// Поле subscription_period.
	SubscriptionPeriod int64 `json:"subscription_period"`
	// Поле subscription_price.
	SubscriptionPrice int64 `json:"subscription_price"`
}

// CreateChatSubscriptionInviteLink Вызов метода Bot API createChatSubscriptionInviteLink.
func (api *API) CreateChatSubscriptionInviteLink(req CreateChatSubscriptionInviteLinkRequest) (ret types.ChatInviteLink, err error) {
	const methodName = "createChatSubscriptionInviteLink"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// CreateForumTopicRequest Параметры вызова CreateForumTopic.
type CreateForumTopicRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле name.
	Name string `json:"name"`
	// Поле icon_color.
	IconColor *int64 `json:"icon_color,omitempty"`
	// Поле icon_custom_emoji_id.
	IconCustomEmojiID *string `json:"icon_custom_emoji_id,omitempty"`
}

// Validate Проверка обязательных полей запроса CreateForumTopicRequest.
func (r CreateForumTopicRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.Name == "" {
		err = fmt.Errorf(errRequiredField, "name")
		return
	}
	return
}

// CreateForumTopic Вызов метода Bot API createForumTopic.
func (api *API) CreateForumTopic(req CreateForumTopicRequest) (ret types.ForumTopic, err error) {
	const methodName = "createForumTopic"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// DeclineChatJoinRequestRequest Параметры вызова DeclineChatJoinRequest.
type DeclineChatJoinRequestRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле user_id.
	UserID int64 `json:"user_id"`
}

// DeclineChatJoinRequest Вызов метода Bot API declineChatJoinRequest.
func (api *API) DeclineChatJoinRequest(req DeclineChatJoinRequestRequest) (err error) {
	const methodName = "declineChatJoinRequest"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// DeleteBusinessAccountGiftRequest Параметры вызова DeleteBusinessAccountGift.
type DeleteBusinessAccountGiftRequest struct {
	// Поле business_connection_id.
	BusinessConnectionID string `json:"business_connection_id"`
	// Поле owned_gift_id.
	OwnedGiftID string `json:"owned_gift_id"`
}

// Validate Проверка обязательных полей запроса DeleteBusinessAccountGiftRequest.
func (r DeleteBusinessAccountGiftRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.BusinessConnectionID == "" {
		err = fmt.Errorf(errRequiredField, "business_connection_id")
		return
	}
	if r.OwnedGiftID == "" {
		err = fmt.Errorf(errRequiredField, "owned_gift_id")
		return
	}
	return
}

// DeleteBusinessAccountGift Вызов метода Bot API deleteBusinessAccountGift.
func (api *API) DeleteBusinessAccountGift(req DeleteBusinessAccountGiftRequest) (err error) {
	const methodName = "deleteBusinessAccountGift"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// DeleteBusinessMessagesRequest Параметры вызова DeleteBusinessMessages.
type DeleteBusinessMessagesRequest struct {
	// Поле business_connection_id.
	BusinessConnectionID string `json:"business_connection_id"`
	// Поле message_ids.
	MessageIDs []int64 `json:"message_ids"`
}

// Validate Проверка обязательных полей запроса DeleteBusinessMessagesRequest.
func (r DeleteBusinessMessagesRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.BusinessConnectionID == "" {
		err = fmt.Errorf(errRequiredField, "business_connection_id")
		return
	}
	return
}

// DeleteBusinessMessages Вызов метода Bot API deleteBusinessMessages.
func (api *API) DeleteBusinessMessages(req DeleteBusinessMessagesRequest) (err error) {
	const methodName = "deleteBusinessMessages"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// DeleteChatPhotoRequest Параметры вызова DeleteChatPhoto.
type DeleteChatPhotoRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
}

// DeleteChatPhoto Вызов метода Bot API deleteChatPhoto.
func (api *API) DeleteChatPhoto(req DeleteChatPhotoRequest) (err error) {
	const methodName = "deleteChatPhoto"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// DeleteChatStickerSetRequest Параметры вызова DeleteChatStickerSet.
type DeleteChatStickerSetRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
}

// DeleteChatStickerSet Вызов метода Bot API deleteChatStickerSet.
func (api *API) DeleteChatStickerSet(req DeleteChatStickerSetRequest) (err error) {
	const methodName = "deleteChatStickerSet"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// DeleteForumTopicRequest Параметры вызова DeleteForumTopic.
type DeleteForumTopicRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле message_thread_id.
	MessageThreadID int64 `json:"message_thread_id"`
}

// DeleteForumTopic Вызов метода Bot API deleteForumTopic.
func (api *API) DeleteForumTopic(req DeleteForumTopicRequest) (err error) {
	const methodName = "deleteForumTopic"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// DeleteMyCommandsRequest Параметры вызова DeleteMyCommands.
type DeleteMyCommandsRequest struct {
	// Поле scope.
	Scope types.BotCommandScope `json:"scope,omitempty"`
	// Поле language_code.
	LanguageCode *string `json:"language_code,omitempty"`
}

// DeleteMyCommands Вызов метода Bot API deleteMyCommands.
func (api *API) DeleteMyCommands(req DeleteMyCommandsRequest) (err error) {
	const methodName = "deleteMyCommands"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// DeleteStoryRequest Параметры вызова DeleteStory.
type DeleteStoryRequest struct {
	// Поле business_connection_id.
	BusinessConnectionID string `json:"business_connection_id"`
	// Поле story_id.
	StoryID int64 `json:"story_id"`
}

// Validate Проверка обязательных полей запроса DeleteStoryRequest.
func (r DeleteStoryRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.BusinessConnectionID == "" {
		err = fmt.Errorf(errRequiredField, "business_connection_id")
		return
	}
	return
}

// DeleteStory Вызов метода Bot API deleteStory.
func (api *API) DeleteStory(req DeleteStoryRequest) (err error) {
	const methodName = "deleteStory"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// EditChatInviteLinkRequest Параметры вызова EditChatInviteLink.
type EditChatInviteLinkRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле invite_link.
	InviteLink string `json:"invite_link"`
	// Поле name.
	Name *string `json:"name,omitempty"`
	// Поле expire_date.
	ExpireDate *types.Time `json:"expire_date,omitempty"`
	// Поле member_limit.
	MemberLimit *int64 `json:"member_limit,omitempty"`
	// Поле creates_join_request.
	CreatesJoinRequest *bool `json:"creates_join_request,omitempty"`
}

// Validate Проверка обязательных полей запроса EditChatInviteLinkRequest.
func (r EditChatInviteLinkRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.InviteLink == "" {
		err = fmt.Errorf(errRequiredField, "invite_link")
		return
	}
	return
}

// EditChatInviteLink Вызов метода Bot API editChatInviteLink.
func (api *API) EditChatInviteLink(req EditChatInviteLinkRequest) (ret types.ChatInviteLink, err error) {
	const methodName = "editChatInviteLink"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// EditChatSubscriptionInviteLinkRequest Параметры вызова EditChatSubscriptionInviteLink.
type EditChatSubscriptionInviteLinkRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле invite_link.
	InviteLink string `json:"invite_link"`
	// Поле name.
	Name *string `json:"name,omitempty"`
}

// Validate Проверка обязательных полей запроса EditChatSubscriptionInviteLinkRequest.
func (r EditChatSubscriptionInviteLinkRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.InviteLink == "" {
		err = fmt.Errorf(errRequiredField, "invite_link")
		return
	}
	return
}

// EditChatSubscriptionInviteLink Вызов метода Bot API editChatSubscriptionInviteLink.
func (api *API) EditChatSubscriptionInviteLink(req EditChatSubscriptionInviteLinkRequest) (ret types.ChatInviteLink, err error) {
	const methodName = "editChatSubscriptionInviteLink"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// EditForumTopicRequest Параметры вызова EditForumTopic.
type EditForumTopicRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле message_thread_id.
	MessageThreadID int64 `json:"message_thread_id"`
	// Поле name.
	Name *string `json:"name,omitempty"`
	// Поле icon_custom_emoji_id.
	IconCustomEmojiID *string `json:"icon_custom_emoji_id,omitempty"`
}

// EditForumTopic Вызов метода Bot API editForumTopic.
func (api *API) EditForumTopic(req EditForumTopicRequest) (err error) {
	const methodName = "editForumTopic"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// EditGeneralForumTopicRequest Параметры вызова EditGeneralForumTopic.
type EditGeneralForumTopicRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле name.
	Name string `json:"name"`
}

// Validate Проверка обязательных полей запроса EditGeneralForumTopicRequest.
func (r EditGeneralForumTopicRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.Name == "" {
		err = fmt.Errorf(errRequiredField, "name")
		return
	}
	return
}

// EditGeneralForumTopic Вызов метода Bot API editGeneralForumTopic.
func (api *API) EditGeneralForumTopic(req EditGeneralForumTopicRequest) (err error) {
	const methodName = "editGeneralForumTopic"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// EditStoryRequest Параметры вызова EditStory.
type EditStoryRequest struct {
	// Поле business_connection_id.
	BusinessConnectionID string `json:"business_connection_id"`
	// Поле story_id.
	StoryID int64 `json:"story_id"`
	// Поле content.
	Content types.InputStoryContent `json:"content"`
	// Поле caption.
	Caption *string `json:"caption,omitempty"`
	// Поле parse_mode.
	ParseMode *string `json:"parse_mode,omitempty"`
	// Поле caption_entities.
	CaptionEntities []types.MessageEntity `json:"caption_entities,omitempty"`
	// Поле areas.
	Areas []types.StoryArea `json:"areas,omitempty"`
}

// Validate Проверка обязательных полей запроса EditStoryRequest.
func (r EditStoryRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.BusinessConnectionID == "" {
		err = fmt.Errorf(errRequiredField, "business_connection_id")
		return
	}
	return
}

// EditStory Вызов метода Bot API editStory.
func (api *API) EditStory(req EditStoryRequest) (ret types.Story, err error) {
	const methodName = "editStory"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// ExportChatInviteLinkRequest Параметры вызова ExportChatInviteLink.
type ExportChatInviteLinkRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
}

// ExportChatInviteLink Вызов метода Bot API exportChatInviteLink.
func (api *API) ExportChatInviteLink(req ExportChatInviteLinkRequest) (ret string, err error) {
	const methodName = "exportChatInviteLink"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// GetAvailableGiftsRequest Параметры вызова GetAvailableGifts.
type GetAvailableGiftsRequest struct {
}

// GetAvailableGifts Вызов метода Bot API getAvailableGifts.
func (api *API) GetAvailableGifts(req GetAvailableGiftsRequest) (ret types.Gifts, err error) {
	const methodName = "getAvailableGifts"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// GetBusinessAccountGiftsRequest Параметры вызова GetBusinessAccountGifts.
type GetBusinessAccountGiftsRequest struct {
	// Поле business_connection_id.
	BusinessConnectionID string `json:"business_connection_id"`
	// Поле exclude_unsaved.
	ExcludeUnsaved *bool `json:"exclude_unsaved,omitempty"`
	// Поле exclude_saved.
	ExcludeSaved *bool `json:"exclude_saved,omitempty"`
	// Поле exclude_unlimited.
	ExcludeUnlimited *bool `json:"exclude_unlimited,omitempty"`
	// Поле exclude_limited_upgradable.
	ExcludeLimitedUpgradable *bool `json:"exclude_limited_upgradable,omitempty"`
	// Поле exclude_limited_non_upgradable.
	ExcludeLimitedNonUpgradable *bool `json:"exclude_limited_non_upgradable,omitempty"`
	// Поле exclude_unique.
	ExcludeUnique *bool `json:"exclude_unique,omitempty"`
	// Поле exclude_from_blockchain.
	ExcludeFromBlockchain *bool `json:"exclude_from_blockchain,omitempty"`
	// Поле sort_by_price.
	SortByPrice *bool `json:"sort_by_price,omitempty"`
	// Поле offset.
	Offset *string `json:"offset,omitempty"`
	// Поле limit.
	Limit *int32 `json:"limit,omitempty"`
}

// Validate Проверка обязательных полей запроса GetBusinessAccountGiftsRequest.
func (r GetBusinessAccountGiftsRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.BusinessConnectionID == "" {
		err = fmt.Errorf(errRequiredField, "business_connection_id")
		return
	}
	return
}

// GetBusinessAccountGifts Вызов метода Bot API getBusinessAccountGifts.
func (api *API) GetBusinessAccountGifts(req GetBusinessAccountGiftsRequest) (ret types.OwnedGifts, err error) {
	const methodName = "getBusinessAccountGifts"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// GetBusinessAccountStarBalanceRequest Параметры вызова GetBusinessAccountStarBalance.
type GetBusinessAccountStarBalanceRequest struct {
	// Поле business_connection_id.
	BusinessConnectionID string `json:"business_connection_id"`
}

// Validate Проверка обязательных полей запроса GetBusinessAccountStarBalanceRequest.
func (r GetBusinessAccountStarBalanceRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.BusinessConnectionID == "" {
		err = fmt.Errorf(errRequiredField, "business_connection_id")
		return
	}
	return
}

// GetBusinessAccountStarBalance Вызов метода Bot API getBusinessAccountStarBalance.
func (api *API) GetBusinessAccountStarBalance(req GetBusinessAccountStarBalanceRequest) (ret types.StarAmount, err error) {
	const methodName = "getBusinessAccountStarBalance"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// GetBusinessConnectionRequest Параметры вызова GetBusinessConnection.
type GetBusinessConnectionRequest struct {
	// Поле business_connection_id.
	BusinessConnectionID string `json:"business_connection_id"`
}

// Validate Проверка обязательных полей запроса GetBusinessConnectionRequest.
func (r GetBusinessConnectionRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.BusinessConnectionID == "" {
		err = fmt.Errorf(errRequiredField, "business_connection_id")
		return
	}
	return
}

// GetBusinessConnection Вызов метода Bot API getBusinessConnection.
func (api *API) GetBusinessConnection(req GetBusinessConnectionRequest) (ret types.BusinessConnection, err error) {
	const methodName = "getBusinessConnection"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// GetChatAdministratorsRequest Параметры вызова GetChatAdministrators.
type GetChatAdministratorsRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле return_bots.
	ReturnBots *bool `json:"return_bots,omitempty"`
}

// GetChatAdministrators Вызов метода Bot API getChatAdministrators.
func (api *API) GetChatAdministrators(req GetChatAdministratorsRequest) (ret []types.ChatMember, err error) {
	const methodName = "getChatAdministrators"

	var raw []json.RawMessage

	// Получение сырого ответа: результат — список union-объектов.
	if err = api.doRequest(api.ctx, methodName, req, &raw); err != nil {
		return
	}
	ret = make([]types.ChatMember, 0, len(raw))
	for _, item := range raw {
		var elem types.ChatMember
		if elem, err = types.UnmarshalChatMember(item); err != nil {
			err = catalog.Decode.Bind(methodName, err.Error())
			return
		}
		ret = append(ret, elem)
	}

	return
}

// GetChatGiftsRequest Параметры вызова GetChatGifts.
type GetChatGiftsRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле exclude_unsaved.
	ExcludeUnsaved *bool `json:"exclude_unsaved,omitempty"`
	// Поле exclude_saved.
	ExcludeSaved *bool `json:"exclude_saved,omitempty"`
	// Поле exclude_unlimited.
	ExcludeUnlimited *bool `json:"exclude_unlimited,omitempty"`
	// Поле exclude_limited_upgradable.
	ExcludeLimitedUpgradable *bool `json:"exclude_limited_upgradable,omitempty"`
	// Поле exclude_limited_non_upgradable.
	ExcludeLimitedNonUpgradable *bool `json:"exclude_limited_non_upgradable,omitempty"`
	// Поле exclude_from_blockchain.
	ExcludeFromBlockchain *bool `json:"exclude_from_blockchain,omitempty"`
	// Поле exclude_unique.
	ExcludeUnique *bool `json:"exclude_unique,omitempty"`
	// Поле sort_by_price.
	SortByPrice *bool `json:"sort_by_price,omitempty"`
	// Поле offset.
	Offset *string `json:"offset,omitempty"`
	// Поле limit.
	Limit *int32 `json:"limit,omitempty"`
}

// GetChatGifts Вызов метода Bot API getChatGifts.
func (api *API) GetChatGifts(req GetChatGiftsRequest) (ret types.OwnedGifts, err error) {
	const methodName = "getChatGifts"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// GetChatMemberCountRequest Параметры вызова GetChatMemberCount.
type GetChatMemberCountRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
}

// GetChatMemberCount Вызов метода Bot API getChatMemberCount.
func (api *API) GetChatMemberCount(req GetChatMemberCountRequest) (ret int64, err error) {
	const methodName = "getChatMemberCount"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// GetChatMenuButtonRequest Параметры вызова GetChatMenuButton.
type GetChatMenuButtonRequest struct {
	// Поле chat_id.
	ChatID *int64 `json:"chat_id,omitempty"`
}

// GetChatMenuButton Вызов метода Bot API getChatMenuButton.
func (api *API) GetChatMenuButton(req GetChatMenuButtonRequest) (ret types.MenuButton, err error) {
	const methodName = "getChatMenuButton"

	var raw json.RawMessage

	// Получение сырого ответа: результат — union-объект.
	if err = api.doRequest(api.ctx, methodName, req, &raw); err != nil {
		return
	}
	// Разбор union-объекта по дискриминатору.
	if ret, err = types.UnmarshalMenuButton(raw); err != nil {
		err = catalog.Decode.Bind(methodName, err.Error())
	}

	return
}

// GetChatShareThemeBackdropsRequest Параметры вызова GetChatShareThemeBackdrops.
type GetChatShareThemeBackdropsRequest struct {
}

// GetChatShareThemeBackdrops Вызов метода Bot API getChatShareThemeBackdrops.
func (api *API) GetChatShareThemeBackdrops(req GetChatShareThemeBackdropsRequest) (ret types.ChatShareThemeBackdrops, err error) {
	const methodName = "getChatShareThemeBackdrops"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// GetForumTopicIconStickersRequest Параметры вызова GetForumTopicIconStickers.
type GetForumTopicIconStickersRequest struct {
}

// GetForumTopicIconStickers Вызов метода Bot API getForumTopicIconStickers.
func (api *API) GetForumTopicIconStickers(req GetForumTopicIconStickersRequest) (ret []types.Sticker, err error) {
	const methodName = "getForumTopicIconStickers"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// GetManagedBotAccessSettingsRequest Параметры вызова GetManagedBotAccessSettings.
type GetManagedBotAccessSettingsRequest struct {
	// Поле user_id.
	UserID int64 `json:"user_id"`
}

// GetManagedBotAccessSettings Вызов метода Bot API getManagedBotAccessSettings.
func (api *API) GetManagedBotAccessSettings(req GetManagedBotAccessSettingsRequest) (ret types.BotAccessSettings, err error) {
	const methodName = "getManagedBotAccessSettings"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// GetManagedBotTokenRequest Параметры вызова GetManagedBotToken.
type GetManagedBotTokenRequest struct {
	// Поле user_id.
	UserID int64 `json:"user_id"`
}

// GetManagedBotToken Вызов метода Bot API getManagedBotToken.
func (api *API) GetManagedBotToken(req GetManagedBotTokenRequest) (ret string, err error) {
	const methodName = "getManagedBotToken"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// GetMyCommandsRequest Параметры вызова GetMyCommands.
type GetMyCommandsRequest struct {
	// Поле scope.
	Scope types.BotCommandScope `json:"scope,omitempty"`
	// Поле language_code.
	LanguageCode *string `json:"language_code,omitempty"`
}

// GetMyCommands Вызов метода Bot API getMyCommands.
func (api *API) GetMyCommands(req GetMyCommandsRequest) (ret []types.BotCommand, err error) {
	const methodName = "getMyCommands"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// GetMyDefaultAdministratorRightsRequest Параметры вызова GetMyDefaultAdministratorRights.
type GetMyDefaultAdministratorRightsRequest struct {
	// Поле for_channels.
	ForChannels *bool `json:"for_channels,omitempty"`
}

// GetMyDefaultAdministratorRights Вызов метода Bot API getMyDefaultAdministratorRights.
func (api *API) GetMyDefaultAdministratorRights(req GetMyDefaultAdministratorRightsRequest) (ret types.ChatAdministratorRights, err error) {
	const methodName = "getMyDefaultAdministratorRights"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// GetMyDescriptionRequest Параметры вызова GetMyDescription.
type GetMyDescriptionRequest struct {
	// Поле language_code.
	LanguageCode *string `json:"language_code,omitempty"`
}

// GetMyDescription Вызов метода Bot API getMyDescription.
func (api *API) GetMyDescription(req GetMyDescriptionRequest) (ret types.BotDescription, err error) {
	const methodName = "getMyDescription"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// GetMyNameRequest Параметры вызова GetMyName.
type GetMyNameRequest struct {
	// Поле language_code.
	LanguageCode *string `json:"language_code,omitempty"`
}

// GetMyName Вызов метода Bot API getMyName.
func (api *API) GetMyName(req GetMyNameRequest) (ret types.BotName, err error) {
	const methodName = "getMyName"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// GetMyShortDescriptionRequest Параметры вызова GetMyShortDescription.
type GetMyShortDescriptionRequest struct {
	// Поле language_code.
	LanguageCode *string `json:"language_code,omitempty"`
}

// GetMyShortDescription Вызов метода Bot API getMyShortDescription.
func (api *API) GetMyShortDescription(req GetMyShortDescriptionRequest) (ret types.BotShortDescription, err error) {
	const methodName = "getMyShortDescription"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// GetUniqueGiftRequest Параметры вызова GetUniqueGift.
type GetUniqueGiftRequest struct {
	// Поле name.
	Name string `json:"name"`
}

// Validate Проверка обязательных полей запроса GetUniqueGiftRequest.
func (r GetUniqueGiftRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.Name == "" {
		err = fmt.Errorf(errRequiredField, "name")
		return
	}
	return
}

// GetUniqueGift Вызов метода Bot API getUniqueGift.
func (api *API) GetUniqueGift(req GetUniqueGiftRequest) (ret types.UniqueGift, err error) {
	const methodName = "getUniqueGift"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// GetUserChatBoostsRequest Параметры вызова GetUserChatBoosts.
type GetUserChatBoostsRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле user_id.
	UserID int64 `json:"user_id"`
}

// GetUserChatBoosts Вызов метода Bot API getUserChatBoosts.
func (api *API) GetUserChatBoosts(req GetUserChatBoostsRequest) (ret types.UserChatBoosts, err error) {
	const methodName = "getUserChatBoosts"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// GetUserGiftsRequest Параметры вызова GetUserGifts.
type GetUserGiftsRequest struct {
	// Поле user_id.
	UserID int64 `json:"user_id"`
	// Поле exclude_unlimited.
	ExcludeUnlimited *bool `json:"exclude_unlimited,omitempty"`
	// Поле exclude_limited_upgradable.
	ExcludeLimitedUpgradable *bool `json:"exclude_limited_upgradable,omitempty"`
	// Поле exclude_limited_non_upgradable.
	ExcludeLimitedNonUpgradable *bool `json:"exclude_limited_non_upgradable,omitempty"`
	// Поле exclude_from_blockchain.
	ExcludeFromBlockchain *bool `json:"exclude_from_blockchain,omitempty"`
	// Поле exclude_unique.
	ExcludeUnique *bool `json:"exclude_unique,omitempty"`
	// Поле sort_by_price.
	SortByPrice *bool `json:"sort_by_price,omitempty"`
	// Поле offset.
	Offset *string `json:"offset,omitempty"`
	// Поле limit.
	Limit *int32 `json:"limit,omitempty"`
}

// GetUserGifts Вызов метода Bot API getUserGifts.
func (api *API) GetUserGifts(req GetUserGiftsRequest) (ret types.OwnedGifts, err error) {
	const methodName = "getUserGifts"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// GetUserPersonalChatMessagesRequest Параметры вызова GetUserPersonalChatMessages.
type GetUserPersonalChatMessagesRequest struct {
	// Поле user_id.
	UserID int64 `json:"user_id"`
	// Поле limit.
	Limit int32 `json:"limit"`
}

// GetUserPersonalChatMessages Вызов метода Bot API getUserPersonalChatMessages.
func (api *API) GetUserPersonalChatMessages(req GetUserPersonalChatMessagesRequest) (ret []types.Message, err error) {
	const methodName = "getUserPersonalChatMessages"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// GetUserProfileAudiosRequest Параметры вызова GetUserProfileAudios.
type GetUserProfileAudiosRequest struct {
	// Поле user_id.
	UserID int64 `json:"user_id"`
	// Поле offset.
	Offset *int32 `json:"offset,omitempty"`
	// Поле limit.
	Limit *int32 `json:"limit,omitempty"`
}

// GetUserProfileAudios Вызов метода Bot API getUserProfileAudios.
func (api *API) GetUserProfileAudios(req GetUserProfileAudiosRequest) (ret types.UserProfileAudios, err error) {
	const methodName = "getUserProfileAudios"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// GiftPremiumSubscriptionRequest Параметры вызова GiftPremiumSubscription.
type GiftPremiumSubscriptionRequest struct {
	// Поле user_id.
	UserID int64 `json:"user_id"`
	// Поле month_count.
	MonthCount int64 `json:"month_count"`
	// Поле star_count.
	StarCount int64 `json:"star_count"`
	// Поле text.
	Text *string `json:"text,omitempty"`
	// Поле text_parse_mode.
	TextParseMode *string `json:"text_parse_mode,omitempty"`
	// Поле text_entities.
	TextEntities []types.MessageEntity `json:"text_entities,omitempty"`
}

// GiftPremiumSubscription Вызов метода Bot API giftPremiumSubscription.
func (api *API) GiftPremiumSubscription(req GiftPremiumSubscriptionRequest) (err error) {
	const methodName = "giftPremiumSubscription"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// HideGeneralForumTopicRequest Параметры вызова HideGeneralForumTopic.
type HideGeneralForumTopicRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
}

// HideGeneralForumTopic Вызов метода Bot API hideGeneralForumTopic.
func (api *API) HideGeneralForumTopic(req HideGeneralForumTopicRequest) (err error) {
	const methodName = "hideGeneralForumTopic"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// PinChatMessageRequest Параметры вызова PinChatMessage.
type PinChatMessageRequest struct {
	// Поле business_connection_id.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле message_id.
	MessageID int64 `json:"message_id"`
	// Поле disable_notification.
	DisableNotification *bool `json:"disable_notification,omitempty"`
}

// PinChatMessage Вызов метода Bot API pinChatMessage.
func (api *API) PinChatMessage(req PinChatMessageRequest) (err error) {
	const methodName = "pinChatMessage"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// PostStoryRequest Параметры вызова PostStory.
type PostStoryRequest struct {
	// Поле business_connection_id.
	BusinessConnectionID string `json:"business_connection_id"`
	// Поле content.
	Content types.InputStoryContent `json:"content"`
	// Поле active_period.
	ActivePeriod int64 `json:"active_period"`
	// Поле caption.
	Caption *string `json:"caption,omitempty"`
	// Поле parse_mode.
	ParseMode *string `json:"parse_mode,omitempty"`
	// Поле caption_entities.
	CaptionEntities []types.MessageEntity `json:"caption_entities,omitempty"`
	// Поле areas.
	Areas []types.StoryArea `json:"areas,omitempty"`
	// Поле post_to_chat_page.
	PostToChatPage *bool `json:"post_to_chat_page,omitempty"`
	// Поле protect_content.
	ProtectContent *bool `json:"protect_content,omitempty"`
}

// Validate Проверка обязательных полей запроса PostStoryRequest.
func (r PostStoryRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.BusinessConnectionID == "" {
		err = fmt.Errorf(errRequiredField, "business_connection_id")
		return
	}
	return
}

// PostStory Вызов метода Bot API postStory.
func (api *API) PostStory(req PostStoryRequest) (ret types.Story, err error) {
	const methodName = "postStory"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// PromoteChatMemberRequest Параметры вызова PromoteChatMember.
type PromoteChatMemberRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле user_id.
	UserID int64 `json:"user_id"`
	// Поле is_anonymous.
	IsAnonymous *bool `json:"is_anonymous,omitempty"`
	// Поле can_manage_chat.
	CanManageChat *bool `json:"can_manage_chat,omitempty"`
	// Поле can_delete_messages.
	CanDeleteMessages *bool `json:"can_delete_messages,omitempty"`
	// Поле can_manage_video_chats.
	CanManageVideoChats *bool `json:"can_manage_video_chats,omitempty"`
	// Поле can_restrict_members.
	CanRestrictMembers *bool `json:"can_restrict_members,omitempty"`
	// Поле can_promote_members.
	CanPromoteMembers *bool `json:"can_promote_members,omitempty"`
	// Поле can_change_info.
	CanChangeInfo *bool `json:"can_change_info,omitempty"`
	// Поле can_invite_users.
	CanInviteUsers *bool `json:"can_invite_users,omitempty"`
	// Поле can_post_stories.
	CanPostStories *bool `json:"can_post_stories,omitempty"`
	// Поле can_edit_stories.
	CanEditStories *bool `json:"can_edit_stories,omitempty"`
	// Поле can_delete_stories.
	CanDeleteStories *bool `json:"can_delete_stories,omitempty"`
	// Поле can_post_messages.
	CanPostMessages *bool `json:"can_post_messages,omitempty"`
	// Поле can_edit_messages.
	CanEditMessages *bool `json:"can_edit_messages,omitempty"`
	// Поле can_pin_messages.
	CanPinMessages *bool `json:"can_pin_messages,omitempty"`
	// Поле can_manage_topics.
	CanManageTopics *bool `json:"can_manage_topics,omitempty"`
	// Поле can_manage_direct_messages.
	CanManageDirectMessages *bool `json:"can_manage_direct_messages,omitempty"`
	// Поле can_manage_tags.
	CanManageTags *bool `json:"can_manage_tags,omitempty"`
	// Поле can_send_welcome_messages.
	CanSendWelcomeMessages *bool `json:"can_send_welcome_messages,omitempty"`
}

// PromoteChatMember Вызов метода Bot API promoteChatMember.
func (api *API) PromoteChatMember(req PromoteChatMemberRequest) (err error) {
	const methodName = "promoteChatMember"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// ReadBusinessMessageRequest Параметры вызова ReadBusinessMessage.
type ReadBusinessMessageRequest struct {
	// Поле business_connection_id.
	BusinessConnectionID string `json:"business_connection_id"`
	// Поле chat_id.
	ChatID int64 `json:"chat_id"`
	// Поле message_id.
	MessageID int64 `json:"message_id"`
}

// Validate Проверка обязательных полей запроса ReadBusinessMessageRequest.
func (r ReadBusinessMessageRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.BusinessConnectionID == "" {
		err = fmt.Errorf(errRequiredField, "business_connection_id")
		return
	}
	return
}

// ReadBusinessMessage Вызов метода Bot API readBusinessMessage.
func (api *API) ReadBusinessMessage(req ReadBusinessMessageRequest) (err error) {
	const methodName = "readBusinessMessage"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// RemoveBusinessAccountProfilePhotoRequest Параметры вызова RemoveBusinessAccountProfilePhoto.
type RemoveBusinessAccountProfilePhotoRequest struct {
	// Поле business_connection_id.
	BusinessConnectionID string `json:"business_connection_id"`
	// Поле is_public.
	IsPublic *bool `json:"is_public,omitempty"`
}

// Validate Проверка обязательных полей запроса RemoveBusinessAccountProfilePhotoRequest.
func (r RemoveBusinessAccountProfilePhotoRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.BusinessConnectionID == "" {
		err = fmt.Errorf(errRequiredField, "business_connection_id")
		return
	}
	return
}

// RemoveBusinessAccountProfilePhoto Вызов метода Bot API removeBusinessAccountProfilePhoto.
func (api *API) RemoveBusinessAccountProfilePhoto(req RemoveBusinessAccountProfilePhotoRequest) (err error) {
	const methodName = "removeBusinessAccountProfilePhoto"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// RemoveChatVerificationRequest Параметры вызова RemoveChatVerification.
type RemoveChatVerificationRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
}

// RemoveChatVerification Вызов метода Bot API removeChatVerification.
func (api *API) RemoveChatVerification(req RemoveChatVerificationRequest) (err error) {
	const methodName = "removeChatVerification"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// RemoveMyProfilePhotoRequest Параметры вызова RemoveMyProfilePhoto.
type RemoveMyProfilePhotoRequest struct {
}

// RemoveMyProfilePhoto Вызов метода Bot API removeMyProfilePhoto.
func (api *API) RemoveMyProfilePhoto(req RemoveMyProfilePhotoRequest) (err error) {
	const methodName = "removeMyProfilePhoto"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// RemoveUserVerificationRequest Параметры вызова RemoveUserVerification.
type RemoveUserVerificationRequest struct {
	// Поле user_id.
	UserID int64 `json:"user_id"`
}

// RemoveUserVerification Вызов метода Bot API removeUserVerification.
func (api *API) RemoveUserVerification(req RemoveUserVerificationRequest) (err error) {
	const methodName = "removeUserVerification"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// ReopenForumTopicRequest Параметры вызова ReopenForumTopic.
type ReopenForumTopicRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле message_thread_id.
	MessageThreadID int64 `json:"message_thread_id"`
}

// ReopenForumTopic Вызов метода Bot API reopenForumTopic.
func (api *API) ReopenForumTopic(req ReopenForumTopicRequest) (err error) {
	const methodName = "reopenForumTopic"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// ReopenGeneralForumTopicRequest Параметры вызова ReopenGeneralForumTopic.
type ReopenGeneralForumTopicRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
}

// ReopenGeneralForumTopic Вызов метода Bot API reopenGeneralForumTopic.
func (api *API) ReopenGeneralForumTopic(req ReopenGeneralForumTopicRequest) (err error) {
	const methodName = "reopenGeneralForumTopic"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// ReplaceManagedBotTokenRequest Параметры вызова ReplaceManagedBotToken.
type ReplaceManagedBotTokenRequest struct {
	// Поле user_id.
	UserID int64 `json:"user_id"`
}

// ReplaceManagedBotToken Вызов метода Bot API replaceManagedBotToken.
func (api *API) ReplaceManagedBotToken(req ReplaceManagedBotTokenRequest) (ret string, err error) {
	const methodName = "replaceManagedBotToken"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// RepostStoryRequest Параметры вызова RepostStory.
type RepostStoryRequest struct {
	// Поле business_connection_id.
	BusinessConnectionID string `json:"business_connection_id"`
	// Поле from_chat_id.
	FromChatID int64 `json:"from_chat_id"`
	// Поле from_story_id.
	FromStoryID int64 `json:"from_story_id"`
	// Поле active_period.
	ActivePeriod int64 `json:"active_period"`
	// Поле post_to_chat_page.
	PostToChatPage *bool `json:"post_to_chat_page,omitempty"`
	// Поле protect_content.
	ProtectContent *bool `json:"protect_content,omitempty"`
}

// Validate Проверка обязательных полей запроса RepostStoryRequest.
func (r RepostStoryRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.BusinessConnectionID == "" {
		err = fmt.Errorf(errRequiredField, "business_connection_id")
		return
	}
	return
}

// RepostStory Вызов метода Bot API repostStory.
func (api *API) RepostStory(req RepostStoryRequest) (ret types.Story, err error) {
	const methodName = "repostStory"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// RestrictChatMemberRequest Параметры вызова RestrictChatMember.
type RestrictChatMemberRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле user_id.
	UserID int64 `json:"user_id"`
	// Поле permissions.
	Permissions types.ChatPermissions `json:"permissions"`
	// Поле use_independent_chat_permissions.
	UseIndependentChatPermissions *bool `json:"use_independent_chat_permissions,omitempty"`
	// Поле until_date.
	UntilDate *types.Time `json:"until_date,omitempty"`
}

// RestrictChatMember Вызов метода Bot API restrictChatMember.
func (api *API) RestrictChatMember(req RestrictChatMemberRequest) (err error) {
	const methodName = "restrictChatMember"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// RevokeChatInviteLinkRequest Параметры вызова RevokeChatInviteLink.
type RevokeChatInviteLinkRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле invite_link.
	InviteLink string `json:"invite_link"`
}

// Validate Проверка обязательных полей запроса RevokeChatInviteLinkRequest.
func (r RevokeChatInviteLinkRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.InviteLink == "" {
		err = fmt.Errorf(errRequiredField, "invite_link")
		return
	}
	return
}

// RevokeChatInviteLink Вызов метода Bot API revokeChatInviteLink.
func (api *API) RevokeChatInviteLink(req RevokeChatInviteLinkRequest) (ret types.ChatInviteLink, err error) {
	const methodName = "revokeChatInviteLink"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// SavePreparedInlineMessageRequest Параметры вызова SavePreparedInlineMessage.
type SavePreparedInlineMessageRequest struct {
	// Поле user_id.
	UserID int64 `json:"user_id"`
	// Поле result.
	Result types.InlineQueryResult `json:"result"`
	// Поле allow_user_chats.
	AllowUserChats *bool `json:"allow_user_chats,omitempty"`
	// Поле allow_bot_chats.
	AllowBotChats *bool `json:"allow_bot_chats,omitempty"`
	// Поле allow_group_chats.
	AllowGroupChats *bool `json:"allow_group_chats,omitempty"`
	// Поле allow_channel_chats.
	AllowChannelChats *bool `json:"allow_channel_chats,omitempty"`
}

// SavePreparedInlineMessage Вызов метода Bot API savePreparedInlineMessage.
func (api *API) SavePreparedInlineMessage(req SavePreparedInlineMessageRequest) (ret types.PreparedInlineMessage, err error) {
	const methodName = "savePreparedInlineMessage"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// SavePreparedKeyboardButtonRequest Параметры вызова SavePreparedKeyboardButton.
type SavePreparedKeyboardButtonRequest struct {
	// Поле user_id.
	UserID int64 `json:"user_id"`
	// Поле button.
	Button types.KeyboardButton `json:"button"`
}

// SavePreparedKeyboardButton Вызов метода Bot API savePreparedKeyboardButton.
func (api *API) SavePreparedKeyboardButton(req SavePreparedKeyboardButtonRequest) (ret types.PreparedKeyboardButton, err error) {
	const methodName = "savePreparedKeyboardButton"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// SendChatJoinRequestWebAppRequest Параметры вызова SendChatJoinRequestWebApp.
type SendChatJoinRequestWebAppRequest struct {
	// Поле chat_join_request_query_id.
	ChatJoinRequestQueryID string `json:"chat_join_request_query_id"`
	// Поле web_app_url.
	WebAppURL string `json:"web_app_url"`
}

// Validate Проверка обязательных полей запроса SendChatJoinRequestWebAppRequest.
func (r SendChatJoinRequestWebAppRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.ChatJoinRequestQueryID == "" {
		err = fmt.Errorf(errRequiredField, "chat_join_request_query_id")
		return
	}
	if r.WebAppURL == "" {
		err = fmt.Errorf(errRequiredField, "web_app_url")
		return
	}
	return
}

// SendChatJoinRequestWebApp Вызов метода Bot API sendChatJoinRequestWebApp.
func (api *API) SendChatJoinRequestWebApp(req SendChatJoinRequestWebAppRequest) (err error) {
	const methodName = "sendChatJoinRequestWebApp"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SendChecklistRequest Параметры вызова SendChecklist.
type SendChecklistRequest struct {
	// Поле business_connection_id.
	BusinessConnectionID string `json:"business_connection_id"`
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле checklist.
	Checklist types.InputChecklist `json:"checklist"`
	// Поле disable_notification.
	DisableNotification *bool `json:"disable_notification,omitempty"`
	// Поле protect_content.
	ProtectContent *bool `json:"protect_content,omitempty"`
	// Поле message_effect_id.
	MessageEffectID *string `json:"message_effect_id,omitempty"`
	// Поле reply_parameters.
	ReplyParameters *types.ReplyParameters `json:"reply_parameters,omitempty"`
	// Поле reply_markup.
	ReplyMarkup *types.InlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

// Validate Проверка обязательных полей запроса SendChecklistRequest.
func (r SendChecklistRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.BusinessConnectionID == "" {
		err = fmt.Errorf(errRequiredField, "business_connection_id")
		return
	}
	return
}

// SendChecklist Вызов метода Bot API sendChecklist.
func (api *API) SendChecklist(req SendChecklistRequest) (ret types.Message, err error) {
	const methodName = "sendChecklist"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// SendGiftRequest Параметры вызова SendGift.
type SendGiftRequest struct {
	// Поле user_id.
	UserID *int64 `json:"user_id,omitempty"`
	// Поле chat_id.
	ChatID *types.ChatID `json:"chat_id,omitempty"`
	// Поле gift_id.
	GiftID string `json:"gift_id"`
	// Поле pay_for_upgrade.
	PayForUpgrade *bool `json:"pay_for_upgrade,omitempty"`
	// Поле text.
	Text *string `json:"text,omitempty"`
	// Поле text_parse_mode.
	TextParseMode *string `json:"text_parse_mode,omitempty"`
	// Поле text_entities.
	TextEntities []types.MessageEntity `json:"text_entities,omitempty"`
}

// Validate Проверка обязательных полей запроса SendGiftRequest.
func (r SendGiftRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.GiftID == "" {
		err = fmt.Errorf(errRequiredField, "gift_id")
		return
	}
	return
}

// SendGift Вызов метода Bot API sendGift.
func (api *API) SendGift(req SendGiftRequest) (err error) {
	const methodName = "sendGift"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SendMessageDraftRequest Параметры вызова SendMessageDraft.
type SendMessageDraftRequest struct {
	// Поле chat_id.
	ChatID int64 `json:"chat_id"`
	// Поле message_thread_id.
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// Поле draft_id.
	DraftID int64 `json:"draft_id"`
	// Поле text.
	Text *string `json:"text,omitempty"`
	// Поле parse_mode.
	ParseMode *string `json:"parse_mode,omitempty"`
	// Поле entities.
	Entities []types.MessageEntity `json:"entities,omitempty"`
	// Поле can_stop.
	CanStop *bool `json:"can_stop,omitempty"`
	// Поле keep_on_stop.
	KeepOnStop *bool `json:"keep_on_stop,omitempty"`
}

// SendMessageDraft Вызов метода Bot API sendMessageDraft.
func (api *API) SendMessageDraft(req SendMessageDraftRequest) (err error) {
	const methodName = "sendMessageDraft"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SendSharedWidgetRequest Параметры вызова SendSharedWidget.
type SendSharedWidgetRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле message_thread_id.
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// Поле widget_id.
	WidgetID string `json:"widget_id"`
	// Поле chat_data.
	ChatData *string `json:"chat_data,omitempty"`
	// Поле caption.
	Caption *string `json:"caption,omitempty"`
	// Поле parse_mode.
	ParseMode *string `json:"parse_mode,omitempty"`
	// Поле caption_entities.
	CaptionEntities []types.MessageEntity `json:"caption_entities,omitempty"`
	// Поле show_caption_above_media.
	ShowCaptionAboveMedia *bool `json:"show_caption_above_media,omitempty"`
	// Поле disable_notification.
	DisableNotification *bool `json:"disable_notification,omitempty"`
	// Поле protect_content.
	ProtectContent *bool `json:"protect_content,omitempty"`
	// Поле allow_paid_broadcast.
	AllowPaidBroadcast *bool `json:"allow_paid_broadcast,omitempty"`
	// Поле message_effect_id.
	MessageEffectID *string `json:"message_effect_id,omitempty"`
	// Поле reply_parameters.
	ReplyParameters *types.ReplyParameters `json:"reply_parameters,omitempty"`
	// Поле reply_markup.
	ReplyMarkup types.ReplyMarkup `json:"reply_markup,omitempty"`
}

// Validate Проверка обязательных полей запроса SendSharedWidgetRequest.
func (r SendSharedWidgetRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.WidgetID == "" {
		err = fmt.Errorf(errRequiredField, "widget_id")
		return
	}
	return
}

// SendSharedWidget Вызов метода Bot API sendSharedWidget.
func (api *API) SendSharedWidget(req SendSharedWidgetRequest) (ret types.Message, err error) {
	const methodName = "sendSharedWidget"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// SendWidgetRequest Параметры вызова SendWidget.
type SendWidgetRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле message_thread_id.
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// Поле html.
	HTML string `json:"html"`
	// Поле width.
	Width *int32 `json:"width,omitempty"`
	// Поле height.
	Height *int32 `json:"height,omitempty"`
	// Поле public_data.
	PublicData *string `json:"public_data,omitempty"`
	// Поле chat_data.
	ChatData *string `json:"chat_data,omitempty"`
	// Поле caption.
	Caption *string `json:"caption,omitempty"`
	// Поле parse_mode.
	ParseMode *string `json:"parse_mode,omitempty"`
	// Поле caption_entities.
	CaptionEntities []types.MessageEntity `json:"caption_entities,omitempty"`
	// Поле show_caption_above_media.
	ShowCaptionAboveMedia *bool `json:"show_caption_above_media,omitempty"`
	// Поле allow_queries.
	AllowQueries *bool `json:"allow_queries,omitempty"`
	// Поле is_shared.
	IsShared *bool `json:"is_shared,omitempty"`
	// Поле disable_notification.
	DisableNotification *bool `json:"disable_notification,omitempty"`
	// Поле protect_content.
	ProtectContent *bool `json:"protect_content,omitempty"`
	// Поле allow_paid_broadcast.
	AllowPaidBroadcast *bool `json:"allow_paid_broadcast,omitempty"`
	// Поле message_effect_id.
	MessageEffectID *string `json:"message_effect_id,omitempty"`
	// Поле reply_parameters.
	ReplyParameters *types.ReplyParameters `json:"reply_parameters,omitempty"`
	// Поле reply_markup.
	ReplyMarkup types.ReplyMarkup `json:"reply_markup,omitempty"`
}

// Validate Проверка обязательных полей запроса SendWidgetRequest.
func (r SendWidgetRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.HTML == "" {
		err = fmt.Errorf(errRequiredField, "html")
		return
	}
	return
}

// SendWidget Вызов метода Bot API sendWidget.
func (api *API) SendWidget(req SendWidgetRequest) (ret types.Message, err error) {
	const methodName = "sendWidget"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// SetBusinessAccountBioRequest Параметры вызова SetBusinessAccountBio.
type SetBusinessAccountBioRequest struct {
	// Поле business_connection_id.
	BusinessConnectionID string `json:"business_connection_id"`
	// Поле bio.
	Bio *string `json:"bio,omitempty"`
}

// Validate Проверка обязательных полей запроса SetBusinessAccountBioRequest.
func (r SetBusinessAccountBioRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.BusinessConnectionID == "" {
		err = fmt.Errorf(errRequiredField, "business_connection_id")
		return
	}
	return
}

// SetBusinessAccountBio Вызов метода Bot API setBusinessAccountBio.
func (api *API) SetBusinessAccountBio(req SetBusinessAccountBioRequest) (err error) {
	const methodName = "setBusinessAccountBio"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetBusinessAccountGiftSettingsRequest Параметры вызова SetBusinessAccountGiftSettings.
type SetBusinessAccountGiftSettingsRequest struct {
	// Поле business_connection_id.
	BusinessConnectionID string `json:"business_connection_id"`
	// Поле show_gift_button.
	ShowGiftButton bool `json:"show_gift_button"`
	// Поле accepted_gift_types.
	AcceptedGiftTypes types.AcceptedGiftTypes `json:"accepted_gift_types"`
}

// Validate Проверка обязательных полей запроса SetBusinessAccountGiftSettingsRequest.
func (r SetBusinessAccountGiftSettingsRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.BusinessConnectionID == "" {
		err = fmt.Errorf(errRequiredField, "business_connection_id")
		return
	}
	return
}

// SetBusinessAccountGiftSettings Вызов метода Bot API setBusinessAccountGiftSettings.
func (api *API) SetBusinessAccountGiftSettings(req SetBusinessAccountGiftSettingsRequest) (err error) {
	const methodName = "setBusinessAccountGiftSettings"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetBusinessAccountNameRequest Параметры вызова SetBusinessAccountName.
type SetBusinessAccountNameRequest struct {
	// Поле business_connection_id.
	BusinessConnectionID string `json:"business_connection_id"`
	// Поле first_name.
	FirstName string `json:"first_name"`
	// Поле last_name.
	LastName *string `json:"last_name,omitempty"`
}

// Validate Проверка обязательных полей запроса SetBusinessAccountNameRequest.
func (r SetBusinessAccountNameRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.BusinessConnectionID == "" {
		err = fmt.Errorf(errRequiredField, "business_connection_id")
		return
	}
	if r.FirstName == "" {
		err = fmt.Errorf(errRequiredField, "first_name")
		return
	}
	return
}

// SetBusinessAccountName Вызов метода Bot API setBusinessAccountName.
func (api *API) SetBusinessAccountName(req SetBusinessAccountNameRequest) (err error) {
	const methodName = "setBusinessAccountName"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetBusinessAccountUsernameRequest Параметры вызова SetBusinessAccountUsername.
type SetBusinessAccountUsernameRequest struct {
	// Поле business_connection_id.
	BusinessConnectionID string `json:"business_connection_id"`
	// Поле username.
	Username *string `json:"username,omitempty"`
}

// Validate Проверка обязательных полей запроса SetBusinessAccountUsernameRequest.
func (r SetBusinessAccountUsernameRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.BusinessConnectionID == "" {
		err = fmt.Errorf(errRequiredField, "business_connection_id")
		return
	}
	return
}

// SetBusinessAccountUsername Вызов метода Bot API setBusinessAccountUsername.
func (api *API) SetBusinessAccountUsername(req SetBusinessAccountUsernameRequest) (err error) {
	const methodName = "setBusinessAccountUsername"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetChatAdministratorCustomTitleRequest Параметры вызова SetChatAdministratorCustomTitle.
type SetChatAdministratorCustomTitleRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле user_id.
	UserID int64 `json:"user_id"`
	// Поле custom_title.
	CustomTitle string `json:"custom_title"`
}

// Validate Проверка обязательных полей запроса SetChatAdministratorCustomTitleRequest.
func (r SetChatAdministratorCustomTitleRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.CustomTitle == "" {
		err = fmt.Errorf(errRequiredField, "custom_title")
		return
	}
	return
}

// SetChatAdministratorCustomTitle Вызов метода Bot API setChatAdministratorCustomTitle.
func (api *API) SetChatAdministratorCustomTitle(req SetChatAdministratorCustomTitleRequest) (err error) {
	const methodName = "setChatAdministratorCustomTitle"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetChatDescriptionRequest Параметры вызова SetChatDescription.
type SetChatDescriptionRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле description.
	Description *string `json:"description,omitempty"`
}

// SetChatDescription Вызов метода Bot API setChatDescription.
func (api *API) SetChatDescription(req SetChatDescriptionRequest) (err error) {
	const methodName = "setChatDescription"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetChatMemberTagRequest Параметры вызова SetChatMemberTag.
type SetChatMemberTagRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле user_id.
	UserID int64 `json:"user_id"`
	// Поле tag.
	Tag *string `json:"tag,omitempty"`
}

// SetChatMemberTag Вызов метода Bot API setChatMemberTag.
func (api *API) SetChatMemberTag(req SetChatMemberTagRequest) (err error) {
	const methodName = "setChatMemberTag"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetChatMenuButtonRequest Параметры вызова SetChatMenuButton.
type SetChatMenuButtonRequest struct {
	// Поле chat_id.
	ChatID *int64 `json:"chat_id,omitempty"`
	// Поле menu_button.
	MenuButton types.MenuButton `json:"menu_button,omitempty"`
}

// SetChatMenuButton Вызов метода Bot API setChatMenuButton.
func (api *API) SetChatMenuButton(req SetChatMenuButtonRequest) (err error) {
	const methodName = "setChatMenuButton"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetChatPermissionsRequest Параметры вызова SetChatPermissions.
type SetChatPermissionsRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле permissions.
	Permissions types.ChatPermissions `json:"permissions"`
	// Поле use_independent_chat_permissions.
	UseIndependentChatPermissions *bool `json:"use_independent_chat_permissions,omitempty"`
}

// SetChatPermissions Вызов метода Bot API setChatPermissions.
func (api *API) SetChatPermissions(req SetChatPermissionsRequest) (err error) {
	const methodName = "setChatPermissions"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetChatStickerSetRequest Параметры вызова SetChatStickerSet.
type SetChatStickerSetRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле sticker_set_name.
	StickerSetName string `json:"sticker_set_name"`
}

// Validate Проверка обязательных полей запроса SetChatStickerSetRequest.
func (r SetChatStickerSetRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.StickerSetName == "" {
		err = fmt.Errorf(errRequiredField, "sticker_set_name")
		return
	}
	return
}

// SetChatStickerSet Вызов метода Bot API setChatStickerSet.
func (api *API) SetChatStickerSet(req SetChatStickerSetRequest) (err error) {
	const methodName = "setChatStickerSet"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetChatTitleRequest Параметры вызова SetChatTitle.
type SetChatTitleRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле title.
	Title string `json:"title"`
}

// Validate Проверка обязательных полей запроса SetChatTitleRequest.
func (r SetChatTitleRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.Title == "" {
		err = fmt.Errorf(errRequiredField, "title")
		return
	}
	return
}

// SetChatTitle Вызов метода Bot API setChatTitle.
func (api *API) SetChatTitle(req SetChatTitleRequest) (err error) {
	const methodName = "setChatTitle"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetManagedBotAccessSettingsRequest Параметры вызова SetManagedBotAccessSettings.
type SetManagedBotAccessSettingsRequest struct {
	// Поле user_id.
	UserID int64 `json:"user_id"`
	// Поле is_access_restricted.
	IsAccessRestricted bool `json:"is_access_restricted"`
	// Поле added_user_ids.
	AddedUserIDs []int64 `json:"added_user_ids,omitempty"`
}

// SetManagedBotAccessSettings Вызов метода Bot API setManagedBotAccessSettings.
func (api *API) SetManagedBotAccessSettings(req SetManagedBotAccessSettingsRequest) (err error) {
	const methodName = "setManagedBotAccessSettings"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetMyCommandsRequest Параметры вызова SetMyCommands.
type SetMyCommandsRequest struct {
	// Поле commands.
	Commands []types.BotCommand `json:"commands"`
	// Поле scope.
	Scope types.BotCommandScope `json:"scope,omitempty"`
	// Поле language_code.
	LanguageCode *string `json:"language_code,omitempty"`
}

// SetMyCommands Вызов метода Bot API setMyCommands.
func (api *API) SetMyCommands(req SetMyCommandsRequest) (err error) {
	const methodName = "setMyCommands"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetMyDefaultAdministratorRightsRequest Параметры вызова SetMyDefaultAdministratorRights.
type SetMyDefaultAdministratorRightsRequest struct {
	// Поле rights.
	Rights *types.ChatAdministratorRights `json:"rights,omitempty"`
	// Поле for_channels.
	ForChannels *bool `json:"for_channels,omitempty"`
}

// SetMyDefaultAdministratorRights Вызов метода Bot API setMyDefaultAdministratorRights.
func (api *API) SetMyDefaultAdministratorRights(req SetMyDefaultAdministratorRightsRequest) (err error) {
	const methodName = "setMyDefaultAdministratorRights"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetMyDescriptionRequest Параметры вызова SetMyDescription.
type SetMyDescriptionRequest struct {
	// Поле description.
	Description *string `json:"description,omitempty"`
	// Поле language_code.
	LanguageCode *string `json:"language_code,omitempty"`
}

// SetMyDescription Вызов метода Bot API setMyDescription.
func (api *API) SetMyDescription(req SetMyDescriptionRequest) (err error) {
	const methodName = "setMyDescription"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetMyNameRequest Параметры вызова SetMyName.
type SetMyNameRequest struct {
	// Поле name.
	Name *string `json:"name,omitempty"`
	// Поле language_code.
	LanguageCode *string `json:"language_code,omitempty"`
}

// SetMyName Вызов метода Bot API setMyName.
func (api *API) SetMyName(req SetMyNameRequest) (err error) {
	const methodName = "setMyName"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetMySettingsRequest Параметры вызова SetMySettings.
type SetMySettingsRequest struct {
	// Поле supports_inline_queries.
	SupportsInlineQueries *bool `json:"supports_inline_queries,omitempty"`
	// Поле inline_query_placeholder.
	InlineQueryPlaceholder *string `json:"inline_query_placeholder,omitempty"`
	// Поле needs_inline_query_location.
	NeedsInlineQueryLocation *bool `json:"needs_inline_query_location,omitempty"`
	// Поле inline_feedback_share_denominator.
	InlineFeedbackShareDenominator *int64 `json:"inline_feedback_share_denominator,omitempty"`
	// Поле can_join_groups.
	CanJoinGroups *bool `json:"can_join_groups,omitempty"`
	// Поле can_read_all_group_messages.
	CanReadAllGroupMessages *bool `json:"can_read_all_group_messages,omitempty"`
	// Поле can_connect_to_business.
	CanConnectToBusiness *bool `json:"can_connect_to_business,omitempty"`
	// Поле can_manage_bots.
	CanManageBots *bool `json:"can_manage_bots,omitempty"`
	// Поле supports_guest_queries.
	SupportsGuestQueries *bool `json:"supports_guest_queries,omitempty"`
	// Поле supports_join_request_queries.
	SupportsJoinRequestQueries *bool `json:"supports_join_request_queries,omitempty"`
	// Поле has_topics_enabled.
	HasTopicsEnabled *bool `json:"has_topics_enabled,omitempty"`
	// Поле allows_users_to_create_topics.
	AllowsUsersToCreateTopics *bool `json:"allows_users_to_create_topics,omitempty"`
	// Поле has_topic_sidebar.
	HasTopicSidebar *bool `json:"has_topic_sidebar,omitempty"`
	// Поле can_communicate_with_bots.
	CanCommunicateWithBots *bool `json:"can_communicate_with_bots,omitempty"`
	// Поле callback_query_mode.
	CallbackQueryMode *string `json:"callback_query_mode,omitempty"`
}

// SetMySettings Вызов метода Bot API setMySettings.
func (api *API) SetMySettings(req SetMySettingsRequest) (err error) {
	const methodName = "setMySettings"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetMyShortDescriptionRequest Параметры вызова SetMyShortDescription.
type SetMyShortDescriptionRequest struct {
	// Поле short_description.
	ShortDescription *string `json:"short_description,omitempty"`
	// Поле language_code.
	LanguageCode *string `json:"language_code,omitempty"`
}

// SetMyShortDescription Вызов метода Bot API setMyShortDescription.
func (api *API) SetMyShortDescription(req SetMyShortDescriptionRequest) (err error) {
	const methodName = "setMyShortDescription"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SetUserEmojiStatusRequest Параметры вызова SetUserEmojiStatus.
type SetUserEmojiStatusRequest struct {
	// Поле user_id.
	UserID int64 `json:"user_id"`
	// Поле emoji_status_custom_emoji_id.
	EmojiStatusCustomEmojiID *string `json:"emoji_status_custom_emoji_id,omitempty"`
	// Поле emoji_status_expiration_date.
	EmojiStatusExpirationDate *int64 `json:"emoji_status_expiration_date,omitempty"`
}

// SetUserEmojiStatus Вызов метода Bot API setUserEmojiStatus.
func (api *API) SetUserEmojiStatus(req SetUserEmojiStatusRequest) (err error) {
	const methodName = "setUserEmojiStatus"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// TransferBusinessAccountStarsRequest Параметры вызова TransferBusinessAccountStars.
type TransferBusinessAccountStarsRequest struct {
	// Поле business_connection_id.
	BusinessConnectionID string `json:"business_connection_id"`
	// Поле star_count.
	StarCount int64 `json:"star_count"`
}

// Validate Проверка обязательных полей запроса TransferBusinessAccountStarsRequest.
func (r TransferBusinessAccountStarsRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.BusinessConnectionID == "" {
		err = fmt.Errorf(errRequiredField, "business_connection_id")
		return
	}
	return
}

// TransferBusinessAccountStars Вызов метода Bot API transferBusinessAccountStars.
func (api *API) TransferBusinessAccountStars(req TransferBusinessAccountStarsRequest) (err error) {
	const methodName = "transferBusinessAccountStars"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// TransferGiftRequest Параметры вызова TransferGift.
type TransferGiftRequest struct {
	// Поле business_connection_id.
	BusinessConnectionID string `json:"business_connection_id"`
	// Поле owned_gift_id.
	OwnedGiftID string `json:"owned_gift_id"`
	// Поле new_owner_chat_id.
	NewOwnerChatID int64 `json:"new_owner_chat_id"`
	// Поле star_count.
	StarCount *int64 `json:"star_count,omitempty"`
}

// Validate Проверка обязательных полей запроса TransferGiftRequest.
func (r TransferGiftRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.BusinessConnectionID == "" {
		err = fmt.Errorf(errRequiredField, "business_connection_id")
		return
	}
	if r.OwnedGiftID == "" {
		err = fmt.Errorf(errRequiredField, "owned_gift_id")
		return
	}
	return
}

// TransferGift Вызов метода Bot API transferGift.
func (api *API) TransferGift(req TransferGiftRequest) (err error) {
	const methodName = "transferGift"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// UnbanChatMemberRequest Параметры вызова UnbanChatMember.
type UnbanChatMemberRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле user_id.
	UserID int64 `json:"user_id"`
	// Поле only_if_banned.
	OnlyIfBanned *bool `json:"only_if_banned,omitempty"`
}

// UnbanChatMember Вызов метода Bot API unbanChatMember.
func (api *API) UnbanChatMember(req UnbanChatMemberRequest) (err error) {
	const methodName = "unbanChatMember"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// UnbanChatSenderChatRequest Параметры вызова UnbanChatSenderChat.
type UnbanChatSenderChatRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле sender_chat_id.
	SenderChatID int64 `json:"sender_chat_id"`
}

// UnbanChatSenderChat Вызов метода Bot API unbanChatSenderChat.
func (api *API) UnbanChatSenderChat(req UnbanChatSenderChatRequest) (err error) {
	const methodName = "unbanChatSenderChat"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// UnhideGeneralForumTopicRequest Параметры вызова UnhideGeneralForumTopic.
type UnhideGeneralForumTopicRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
}

// UnhideGeneralForumTopic Вызов метода Bot API unhideGeneralForumTopic.
func (api *API) UnhideGeneralForumTopic(req UnhideGeneralForumTopicRequest) (err error) {
	const methodName = "unhideGeneralForumTopic"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// UnpinAllChatMessagesRequest Параметры вызова UnpinAllChatMessages.
type UnpinAllChatMessagesRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
}

// UnpinAllChatMessages Вызов метода Bot API unpinAllChatMessages.
func (api *API) UnpinAllChatMessages(req UnpinAllChatMessagesRequest) (err error) {
	const methodName = "unpinAllChatMessages"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// UnpinAllForumTopicMessagesRequest Параметры вызова UnpinAllForumTopicMessages.
type UnpinAllForumTopicMessagesRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле message_thread_id.
	MessageThreadID int64 `json:"message_thread_id"`
}

// UnpinAllForumTopicMessages Вызов метода Bot API unpinAllForumTopicMessages.
func (api *API) UnpinAllForumTopicMessages(req UnpinAllForumTopicMessagesRequest) (err error) {
	const methodName = "unpinAllForumTopicMessages"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// UnpinAllGeneralForumTopicMessagesRequest Параметры вызова UnpinAllGeneralForumTopicMessages.
type UnpinAllGeneralForumTopicMessagesRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
}

// UnpinAllGeneralForumTopicMessages Вызов метода Bot API unpinAllGeneralForumTopicMessages.
func (api *API) UnpinAllGeneralForumTopicMessages(req UnpinAllGeneralForumTopicMessagesRequest) (err error) {
	const methodName = "unpinAllGeneralForumTopicMessages"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// UnpinChatMessageRequest Параметры вызова UnpinChatMessage.
type UnpinChatMessageRequest struct {
	// Поле business_connection_id.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле message_id.
	MessageID *int64 `json:"message_id,omitempty"`
}

// UnpinChatMessage Вызов метода Bot API unpinChatMessage.
func (api *API) UnpinChatMessage(req UnpinChatMessageRequest) (err error) {
	const methodName = "unpinChatMessage"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// UpgradeGiftRequest Параметры вызова UpgradeGift.
type UpgradeGiftRequest struct {
	// Поле business_connection_id.
	BusinessConnectionID string `json:"business_connection_id"`
	// Поле owned_gift_id.
	OwnedGiftID string `json:"owned_gift_id"`
	// Поле keep_original_details.
	KeepOriginalDetails *bool `json:"keep_original_details,omitempty"`
	// Поле star_count.
	StarCount *int64 `json:"star_count,omitempty"`
}

// Validate Проверка обязательных полей запроса UpgradeGiftRequest.
func (r UpgradeGiftRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.BusinessConnectionID == "" {
		err = fmt.Errorf(errRequiredField, "business_connection_id")
		return
	}
	if r.OwnedGiftID == "" {
		err = fmt.Errorf(errRequiredField, "owned_gift_id")
		return
	}
	return
}

// UpgradeGift Вызов метода Bot API upgradeGift.
func (api *API) UpgradeGift(req UpgradeGiftRequest) (err error) {
	const methodName = "upgradeGift"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// VerifyChatRequest Параметры вызова VerifyChat.
type VerifyChatRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле custom_description.
	CustomDescription *string `json:"custom_description,omitempty"`
	// Поле custom_description_parse_mode.
	CustomDescriptionParseMode *string `json:"custom_description_parse_mode,omitempty"`
	// Поле custom_description_entities.
	CustomDescriptionEntities []types.MessageEntity `json:"custom_description_entities,omitempty"`
}

// VerifyChat Вызов метода Bot API verifyChat.
func (api *API) VerifyChat(req VerifyChatRequest) (err error) {
	const methodName = "verifyChat"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// VerifyUserRequest Параметры вызова VerifyUser.
type VerifyUserRequest struct {
	// Поле user_id.
	UserID int64 `json:"user_id"`
	// Поле custom_description.
	CustomDescription *string `json:"custom_description,omitempty"`
	// Поле custom_description_parse_mode.
	CustomDescriptionParseMode *string `json:"custom_description_parse_mode,omitempty"`
	// Поле custom_description_entities.
	CustomDescriptionEntities []types.MessageEntity `json:"custom_description_entities,omitempty"`
}

// VerifyUser Вызов метода Bot API verifyUser.
func (api *API) VerifyUser(req VerifyUserRequest) (err error) {
	const methodName = "verifyUser"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}
