// Код сгенерирован tools/methodsgen из schema/bot-api.json. НЕ РЕДАКТИРОВАТЬ ВРУЧНУЮ.

package bot

import (
	"fmt"

	"github.com/webnice/tba/v11/types"
)

// AnswerPreCheckoutQueryRequest Параметры вызова AnswerPreCheckoutQuery.
type AnswerPreCheckoutQueryRequest struct {
	// Поле pre_checkout_query_id.
	PreCheckoutQueryID string `json:"pre_checkout_query_id"`
	// Поле ok.
	Ok bool `json:"ok"`
	// Поле error_message.
	ErrorMessage *string `json:"error_message,omitempty"`
}

// Validate Проверка обязательных полей запроса AnswerPreCheckoutQueryRequest.
func (r AnswerPreCheckoutQueryRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.PreCheckoutQueryID == "" {
		err = fmt.Errorf(errRequiredField, "pre_checkout_query_id")
		return
	}
	return
}

// AnswerPreCheckoutQuery Вызов метода Bot API answerPreCheckoutQuery.
func (api *API) AnswerPreCheckoutQuery(req AnswerPreCheckoutQueryRequest) (err error) {
	const methodName = "answerPreCheckoutQuery"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// AnswerShippingQueryRequest Параметры вызова AnswerShippingQuery.
type AnswerShippingQueryRequest struct {
	// Поле shipping_query_id.
	ShippingQueryID string `json:"shipping_query_id"`
	// Поле ok.
	Ok bool `json:"ok"`
	// Поле shipping_options.
	ShippingOptions []types.ShippingOption `json:"shipping_options,omitempty"`
	// Поле error_message.
	ErrorMessage *string `json:"error_message,omitempty"`
}

// Validate Проверка обязательных полей запроса AnswerShippingQueryRequest.
func (r AnswerShippingQueryRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.ShippingQueryID == "" {
		err = fmt.Errorf(errRequiredField, "shipping_query_id")
		return
	}
	return
}

// AnswerShippingQuery Вызов метода Bot API answerShippingQuery.
func (api *API) AnswerShippingQuery(req AnswerShippingQueryRequest) (err error) {
	const methodName = "answerShippingQuery"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// CreateInvoiceLinkRequest Параметры вызова CreateInvoiceLink.
type CreateInvoiceLinkRequest struct {
	// Поле business_connection_id.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// Поле title.
	Title string `json:"title"`
	// Поле description.
	Description string `json:"description"`
	// Поле payload.
	Payload string `json:"payload"`
	// Поле provider_token.
	ProviderToken *string `json:"provider_token,omitempty"`
	// Поле currency.
	Currency string `json:"currency"`
	// Поле prices.
	Prices []types.LabeledPrice `json:"prices"`
	// Поле subscription_period.
	SubscriptionPeriod *int64 `json:"subscription_period,omitempty"`
	// Поле max_tip_amount.
	MaxTipAmount *int64 `json:"max_tip_amount,omitempty"`
	// Поле suggested_tip_amounts.
	SuggestedTipAmounts []int64 `json:"suggested_tip_amounts,omitempty"`
	// Поле provider_data.
	ProviderData *string `json:"provider_data,omitempty"`
	// Поле photo_url.
	PhotoURL *string `json:"photo_url,omitempty"`
	// Поле photo_size.
	PhotoSize *int64 `json:"photo_size,omitempty"`
	// Поле photo_width.
	PhotoWidth *int32 `json:"photo_width,omitempty"`
	// Поле photo_height.
	PhotoHeight *int32 `json:"photo_height,omitempty"`
	// Поле need_name.
	NeedName *bool `json:"need_name,omitempty"`
	// Поле need_phone_number.
	NeedPhoneNumber *bool `json:"need_phone_number,omitempty"`
	// Поле need_email.
	NeedEmail *bool `json:"need_email,omitempty"`
	// Поле need_shipping_address.
	NeedShippingAddress *bool `json:"need_shipping_address,omitempty"`
	// Поле send_phone_number_to_provider.
	SendPhoneNumberToProvider *bool `json:"send_phone_number_to_provider,omitempty"`
	// Поле send_email_to_provider.
	SendEmailToProvider *bool `json:"send_email_to_provider,omitempty"`
	// Поле is_flexible.
	IsFlexible *bool `json:"is_flexible,omitempty"`
}

// Validate Проверка обязательных полей запроса CreateInvoiceLinkRequest.
func (r CreateInvoiceLinkRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.Title == "" {
		err = fmt.Errorf(errRequiredField, "title")
		return
	}
	if r.Description == "" {
		err = fmt.Errorf(errRequiredField, "description")
		return
	}
	if r.Payload == "" {
		err = fmt.Errorf(errRequiredField, "payload")
		return
	}
	if r.Currency == "" {
		err = fmt.Errorf(errRequiredField, "currency")
		return
	}
	return
}

// CreateInvoiceLink Вызов метода Bot API createInvoiceLink.
func (api *API) CreateInvoiceLink(req CreateInvoiceLinkRequest) (ret string, err error) {
	const methodName = "createInvoiceLink"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// EditUserStarSubscriptionRequest Параметры вызова EditUserStarSubscription.
type EditUserStarSubscriptionRequest struct {
	// Поле user_id.
	UserID int64 `json:"user_id"`
	// Поле telegram_payment_charge_id.
	TelegramPaymentChargeID string `json:"telegram_payment_charge_id"`
	// Поле is_canceled.
	IsCanceled bool `json:"is_canceled"`
}

// Validate Проверка обязательных полей запроса EditUserStarSubscriptionRequest.
func (r EditUserStarSubscriptionRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.TelegramPaymentChargeID == "" {
		err = fmt.Errorf(errRequiredField, "telegram_payment_charge_id")
		return
	}
	return
}

// EditUserStarSubscription Вызов метода Bot API editUserStarSubscription.
func (api *API) EditUserStarSubscription(req EditUserStarSubscriptionRequest) (err error) {
	const methodName = "editUserStarSubscription"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// GetMyStarBalanceRequest Параметры вызова GetMyStarBalance.
type GetMyStarBalanceRequest struct {
}

// GetMyStarBalance Вызов метода Bot API getMyStarBalance.
func (api *API) GetMyStarBalance(req GetMyStarBalanceRequest) (ret types.StarAmount, err error) {
	const methodName = "getMyStarBalance"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// GetStarTransactionsRequest Параметры вызова GetStarTransactions.
type GetStarTransactionsRequest struct {
	// Поле offset.
	Offset *int32 `json:"offset,omitempty"`
	// Поле limit.
	Limit *int32 `json:"limit,omitempty"`
}

// GetStarTransactions Вызов метода Bot API getStarTransactions.
func (api *API) GetStarTransactions(req GetStarTransactionsRequest) (ret types.StarTransactions, err error) {
	const methodName = "getStarTransactions"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// RefundStarPaymentRequest Параметры вызова RefundStarPayment.
type RefundStarPaymentRequest struct {
	// Поле user_id.
	UserID int64 `json:"user_id"`
	// Поле telegram_payment_charge_id.
	TelegramPaymentChargeID string `json:"telegram_payment_charge_id"`
}

// Validate Проверка обязательных полей запроса RefundStarPaymentRequest.
func (r RefundStarPaymentRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.TelegramPaymentChargeID == "" {
		err = fmt.Errorf(errRequiredField, "telegram_payment_charge_id")
		return
	}
	return
}

// RefundStarPayment Вызов метода Bot API refundStarPayment.
func (api *API) RefundStarPayment(req RefundStarPaymentRequest) (err error) {
	const methodName = "refundStarPayment"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// SendInvoiceRequest Параметры вызова SendInvoice.
type SendInvoiceRequest struct {
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле message_thread_id.
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// Поле direct_messages_topic_id.
	DirectMessagesTopicID *int64 `json:"direct_messages_topic_id,omitempty"`
	// Поле title.
	Title string `json:"title"`
	// Поле description.
	Description string `json:"description"`
	// Поле payload.
	Payload string `json:"payload"`
	// Поле provider_token.
	ProviderToken *string `json:"provider_token,omitempty"`
	// Поле currency.
	Currency string `json:"currency"`
	// Поле prices.
	Prices []types.LabeledPrice `json:"prices"`
	// Поле max_tip_amount.
	MaxTipAmount *int64 `json:"max_tip_amount,omitempty"`
	// Поле suggested_tip_amounts.
	SuggestedTipAmounts []int64 `json:"suggested_tip_amounts,omitempty"`
	// Поле start_parameter.
	StartParameter *string `json:"start_parameter,omitempty"`
	// Поле provider_data.
	ProviderData *string `json:"provider_data,omitempty"`
	// Поле photo_url.
	PhotoURL *string `json:"photo_url,omitempty"`
	// Поле photo_size.
	PhotoSize *int64 `json:"photo_size,omitempty"`
	// Поле photo_width.
	PhotoWidth *int32 `json:"photo_width,omitempty"`
	// Поле photo_height.
	PhotoHeight *int32 `json:"photo_height,omitempty"`
	// Поле need_name.
	NeedName *bool `json:"need_name,omitempty"`
	// Поле need_phone_number.
	NeedPhoneNumber *bool `json:"need_phone_number,omitempty"`
	// Поле need_email.
	NeedEmail *bool `json:"need_email,omitempty"`
	// Поле need_shipping_address.
	NeedShippingAddress *bool `json:"need_shipping_address,omitempty"`
	// Поле send_phone_number_to_provider.
	SendPhoneNumberToProvider *bool `json:"send_phone_number_to_provider,omitempty"`
	// Поле send_email_to_provider.
	SendEmailToProvider *bool `json:"send_email_to_provider,omitempty"`
	// Поле is_flexible.
	IsFlexible *bool `json:"is_flexible,omitempty"`
	// Поле subscription_period.
	SubscriptionPeriod *int64 `json:"subscription_period,omitempty"`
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
	ReplyMarkup *types.InlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

// Validate Проверка обязательных полей запроса SendInvoiceRequest.
func (r SendInvoiceRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.Title == "" {
		err = fmt.Errorf(errRequiredField, "title")
		return
	}
	if r.Description == "" {
		err = fmt.Errorf(errRequiredField, "description")
		return
	}
	if r.Payload == "" {
		err = fmt.Errorf(errRequiredField, "payload")
		return
	}
	if r.Currency == "" {
		err = fmt.Errorf(errRequiredField, "currency")
		return
	}
	return
}

// SendInvoice Вызов метода Bot API sendInvoice.
func (api *API) SendInvoice(req SendInvoiceRequest) (ret types.Message, err error) {
	const methodName = "sendInvoice"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}
