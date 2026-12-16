package types

import (
	"encoding/json"
	"fmt"
)

// LabeledPrice Этот объект представляет часть цены товаров или услуг.
type LabeledPrice struct {
	// Label Метка порции.
	Label string `json:"label"`
	// Amount Сумма в наименьших единицах валюты.
	Amount int64 `json:"amount"`
}

// Invoice Этот объект содержит основную информацию о счёте.
type Invoice struct {
	// Title Название товара.
	Title string `json:"title"`
	// Description Описание товара.
	Description string `json:"description"`
	// StartParameter Уникальный параметр глубокой ссылки бота для создания этого счёта.
	StartParameter string `json:"start_parameter"`
	// Currency Трёхбуквенный код валюты ISO 4217 или «XTR» для платежей в Telegram Stars.
	Currency string `json:"currency"`
	// TotalAmount Общая сумма в наименьших единицах валюты.
	TotalAmount int64 `json:"total_amount"`
}

// ShippingAddress Этот объект представляет адрес доставки.
type ShippingAddress struct {
	// CountryCode Двухбуквенный код страны ISO 3166-1 alpha-2.
	CountryCode string `json:"country_code"`
	// State Состояние, если применимо.
	State string `json:"state"`
	// City Город.
	City string `json:"city"`
	// StreetLine1 Первая строка адреса.
	StreetLine1 string `json:"street_line1"`
	// StreetLine2 Вторая строка адреса.
	StreetLine2 string `json:"street_line2"`
	// PostCode Почтовый индекс адреса.
	PostCode string `json:"post_code"`
}

// OrderInfo Этот объект представляет информацию о заказе.
type OrderInfo struct {
	// Name Имя пользователя.
	Name string `json:"name,omitempty"`
	// PhoneNumber Номер телефона пользователя.
	PhoneNumber string `json:"phone_number,omitempty"`
	// Email Электронная почта пользователя.
	Email string `json:"email,omitempty"`
	// ShippingAddress Адрес доставки пользователя.
	ShippingAddress *ShippingAddress `json:"shipping_address,omitempty"`
}

// ShippingOption Этот объект представляет один вариант доставки.
type ShippingOption struct {
	// ID Идентификатор варианта доставки.
	ID string `json:"id"`
	// Title Заголовок варианта.
	Title string `json:"title"`
	// Prices Список частей цены.
	Prices []LabeledPrice `json:"prices"`
}

// SuccessfulPayment Этот объект содержит основную информацию об успешном платеже.
type SuccessfulPayment struct {
	// Currency Трёхбуквенный код валюты ISO 4217 или «XTR» для платежей в Telegram Stars.
	Currency string `json:"currency"`
	// TotalAmount Общая сумма в наименьших единицах валюты.
	TotalAmount int64 `json:"total_amount"`
	// InvoicePayload Указанная ботом полезная нагрузка счёта.
	InvoicePayload string `json:"invoice_payload"`
	// SubscriptionExpirationDate Дата истечения срока подписки в Unix-времени.
	SubscriptionExpirationDate int64 `json:"subscription_expiration_date,omitempty"`
	// IsRecurring Истина, если платёж является регулярным платежом за подписку.
	IsRecurring bool `json:"is_recurring,omitempty"`
	// IsFirstRecurring Истина, если платёж является первым платежом за подписку.
	IsFirstRecurring bool `json:"is_first_recurring,omitempty"`
	// ShippingOptionID Идентификатор варианта доставки, выбранного пользователем.
	ShippingOptionID string `json:"shipping_option_id,omitempty"`
	// OrderInfo Информация о заказе, предоставленная пользователем.
	OrderInfo *OrderInfo `json:"order_info,omitempty"`
	// TelegramPaymentChargeID Идентификатор платежа Telegram.
	TelegramPaymentChargeID string `json:"telegram_payment_charge_id"`
	// ProviderPaymentChargeID Идентификатор платежа провайдера.
	ProviderPaymentChargeID string `json:"provider_payment_charge_id"`
}

// RefundedPayment Этот объект содержит основную информацию о возвращённом платеже.
type RefundedPayment struct {
	// Currency Трёхбуквенный код валюты ISO 4217 или «XTR» для платежей в Telegram Stars.
	Currency string `json:"currency"`
	// TotalAmount Возвращённая сумма в наименьших единицах валюты.
	TotalAmount int64 `json:"total_amount"`
	// InvoicePayload Указанная ботом полезная нагрузка счёта.
	InvoicePayload string `json:"invoice_payload"`
	// TelegramPaymentChargeID Идентификатор платежа Telegram.
	TelegramPaymentChargeID string `json:"telegram_payment_charge_id"`
	// ProviderPaymentChargeID Идентификатор платежа провайдера.
	ProviderPaymentChargeID string `json:"provider_payment_charge_id,omitempty"`
}

// ShippingQuery Этот объект содержит информацию о входящем запросе доставки.
type ShippingQuery struct {
	// ID Уникальный идентификатор запроса.
	ID string `json:"id"`
	// From Пользователь, отправивший запрос.
	From User `json:"from"`
	// InvoicePayload Указанная ботом полезная нагрузка счёта.
	InvoicePayload string `json:"invoice_payload"`
	// ShippingAddress Указанный пользователем адрес доставки.
	ShippingAddress ShippingAddress `json:"shipping_address"`
}

// PreCheckoutQuery Этот объект содержит информацию о входящем запросе предоплаты.
type PreCheckoutQuery struct {
	// ID Уникальный идентификатор запроса.
	ID string `json:"id"`
	// From Пользователь, отправивший запрос.
	From User `json:"from"`
	// Currency Трёхбуквенный код валюты ISO 4217 или «XTR» для платежей в Telegram Stars.
	Currency string `json:"currency"`
	// TotalAmount Общая сумма в наименьших единицах валюты.
	TotalAmount int64 `json:"total_amount"`
	// InvoicePayload Указанная ботом полезная нагрузка счёта.
	InvoicePayload string `json:"invoice_payload"`
	// ShippingOptionID Идентификатор выбранного пользователем варианта доставки.
	ShippingOptionID string `json:"shipping_option_id,omitempty"`
	// OrderInfo Информация о заказе, предоставленная пользователем.
	OrderInfo *OrderInfo `json:"order_info,omitempty"`
}

// RevenueWithdrawalStatePending Вывод выполняется.
type RevenueWithdrawalStatePending struct {
	// Type Тип состояния, всегда «pending».
	Type string `json:"type"`
}

// RevenueWithdrawalStateSucceeded Вывод выполнен успешно.
type RevenueWithdrawalStateSucceeded struct {
	// Type Тип состояния, всегда «succeeded».
	Type string `json:"type"`
	// Date Дата завершения вывода в формате Unix-времени.
	Date Time `json:"date"`
	// URL HTTPS URL для просмотра сведений о транзакции.
	URL string `json:"url"`
}

// RevenueWithdrawalStateFailed Вывод не удался, транзакция была возвращена.
type RevenueWithdrawalStateFailed struct {
	// Type Тип состояния, всегда «failed».
	Type string `json:"type"`
}

// AffiliateInfo Содержит информацию о партнёре, получившем комиссию по этой транзакции.
type AffiliateInfo struct {
	// AffiliateUser Бот или пользователь, получивший партнёрскую комиссию.
	AffiliateUser *User `json:"affiliate_user,omitempty"`
	// AffiliateChat Чат, получивший партнёрскую комиссию, если её получил чат.
	AffiliateChat *Chat `json:"affiliate_chat,omitempty"`
	// CommissionPerMille Число Telegram Stars партнёра за каждые 1000 Stars приглашённых пользователей.
	CommissionPerMille int64 `json:"commission_per_mille"`
	// Amount Целочисленное количество Telegram Stars, полученных партнёром.
	Amount int64 `json:"amount"`
	// NanostarAmount Число долей 1/1000000000 от Telegram Stars партнёра.
	NanostarAmount int64 `json:"nanostar_amount,omitempty"`
}

// TransactionPartnerUser Описывает транзакцию с пользователем.
type TransactionPartnerUser struct {
	// Type Тип партнёра по транзакции, всегда «user».
	Type string `json:"type"`
	// TransactionType Тип транзакции.
	TransactionType string `json:"transaction_type"`
	// User Информация о пользователе.
	User User `json:"user"`
	// Affiliate Информация о партнёре, получившем комиссию по этой транзакции.
	Affiliate *AffiliateInfo `json:"affiliate,omitempty"`
	// InvoicePayload Указанная ботом полезная нагрузка счёта; только для транзакций «invoice_payment».
	InvoicePayload string `json:"invoice_payload,omitempty"`
	// SubscriptionPeriod Длительность платной подписки; только для транзакций «invoice_payment».
	SubscriptionPeriod int64 `json:"subscription_period,omitempty"`
	// PaidMedia Информация о платном медиа, купленном пользователем.
	PaidMedia []PaidMedia `json:"paid_media,omitempty"`
	// PaidMediaPayload Указанная ботом полезная нагрузка платного медиа.
	PaidMediaPayload string `json:"paid_media_payload,omitempty"`
	// Gift Подарок, отправленный ботом пользователю; только для транзакций «gift_purchase».
	Gift *Gift `json:"gift,omitempty"`
	// PremiumSubscriptionDuration Количество месяцев подаренной подписки Telegram Premium.
	PremiumSubscriptionDuration int32 `json:"premium_subscription_duration,omitempty"`
}

// UnmarshalJSON Десериализация объекта TransactionPartnerUser с union-полями.
//
//goland:noinspection GoMixedReceiverTypes,GoErrorStringFormat
func (tpu *TransactionPartnerUser) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "TransactionPartnerUser: не удалось разобрать union-поле %s: %v."

	type transactionPartnerUserAlias TransactionPartnerUser

	var aux struct {
		transactionPartnerUserAlias
		PaidMedia []json.RawMessage `json:"paid_media,omitempty"`
	}

	err = json.Unmarshal(data, &aux)
	if err != nil {
		return err
	}

	*tpu = TransactionPartnerUser(aux.transactionPartnerUserAlias)

	if len(aux.PaidMedia) > 0 {
		tpu.PaidMedia = make([]PaidMedia, 0, len(aux.PaidMedia))

		var item PaidMedia

		for _, raw := range aux.PaidMedia {
			item, err = unmarshalPaidMedia(raw)
			if err != nil {
				return fmt.Errorf(errTemplate, "paid_media", err)
			}

			tpu.PaidMedia = append(tpu.PaidMedia, item)
		}
	}

	return nil
}

// TransactionPartnerChat Описывает транзакцию с чатом.
type TransactionPartnerChat struct {
	// Type Тип партнёра по транзакции, всегда «chat».
	Type string `json:"type"`
	// Chat Информация о чате.
	Chat Chat `json:"chat"`
	// Gift Подарок, отправленный ботом в чат.
	Gift *Gift `json:"gift,omitempty"`
}

// TransactionPartnerAffiliateProgram Партнёрская программа, начислившая комиссию по транзакции.
type TransactionPartnerAffiliateProgram struct {
	// Type Тип партнёра по транзакции, всегда «affiliate_program».
	Type string `json:"type"`
	// SponsorUser Информация о боте, спонсировавшем партнёрскую программу.
	SponsorUser *User `json:"sponsor_user,omitempty"`
	// CommissionPerMille Число Telegram Stars бота за каждые 1000 Stars приглашённых пользователей.
	CommissionPerMille int64 `json:"commission_per_mille"`
}

// TransactionPartnerFragment Описывает транзакцию вывода средств через Fragment.
type TransactionPartnerFragment struct {
	// Type Тип партнёра по транзакции, всегда «fragment».
	Type string `json:"type"`
	// WithdrawalState Состояние транзакции, если транзакция исходящая.
	WithdrawalState RevenueWithdrawalState `json:"withdrawal_state,omitempty"`
}

// UnmarshalJSON Десериализация объекта TransactionPartnerFragment с union-полями.
//
//goland:noinspection GoMixedReceiverTypes,GoErrorStringFormat
func (tpf *TransactionPartnerFragment) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "TransactionPartnerFragment: не удалось разобрать union-поле %s: %v."
	type transactionPartnerFragmentAlias TransactionPartnerFragment
	var (
		aux = struct {
			WithdrawalState json.RawMessage `json:"withdrawal_state"`
			*transactionPartnerFragmentAlias
		}{transactionPartnerFragmentAlias: (*transactionPartnerFragmentAlias)(tpf)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.WithdrawalState) > 0 {
		if tpf.WithdrawalState, err = unmarshalRevenueWithdrawalState(aux.WithdrawalState); err != nil {
			err = fmt.Errorf(errTemplate, "withdrawal_state", err)
			return
		}
	}

	return
}

// TransactionPartnerTelegramAds Описывает транзакцию вывода средств на платформу Telegram Ads.
type TransactionPartnerTelegramAds struct {
	// Type Тип партнёра по транзакции, всегда «telegram_ads».
	Type string `json:"type"`
}

// TransactionPartnerTelegramApi Описывает транзакцию с оплатой платной рассылки.
type TransactionPartnerTelegramApi struct {
	// Type Тип партнёра по транзакции, всегда «telegram_api».
	Type string `json:"type"`
	// RequestCount Число успешных запросов, превысивших обычные лимиты и поэтому оплаченных.
	RequestCount int64 `json:"request_count"`
}

// TransactionPartnerOther Описывает транзакцию с неизвестным источником или получателем.
type TransactionPartnerOther struct {
	// Type Тип партнёра по транзакции, всегда «other».
	Type string `json:"type"`
}

// StarTransaction Этот объект описывает транзакцию Telegram Stars.
type StarTransaction struct {
	// ID Уникальный идентификатор транзакции.
	ID string `json:"id"`
	// Amount Целочисленное количество Telegram Stars, переведённых транзакцией.
	Amount int64 `json:"amount"`
	// NanostarAmount Число долей 1/1000000000 от Telegram Stars, переданных транзакцией.
	NanostarAmount int64 `json:"nanostar_amount,omitempty"`
	// Date Дата создания транзакции в формате Unix-времени.
	Date Time `json:"date"`
	// Source Источник входящей транзакции; только для входящих транзакций.
	Source TransactionPartner `json:"source,omitempty"`
	// Receiver Получатель исходящей транзакции; только для исходящих транзакций.
	Receiver TransactionPartner `json:"receiver,omitempty"`
}

// UnmarshalJSON Десериализация объекта StarTransaction с union-полями.
//
//goland:noinspection GoErrorStringFormat
func (st *StarTransaction) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "StarTransaction: не удалось разобрать union-поле %s: %v."
	type starTransactionAlias StarTransaction
	var (
		aux = struct {
			Source   json.RawMessage `json:"source"`
			Receiver json.RawMessage `json:"receiver"`
			*starTransactionAlias
		}{starTransactionAlias: (*starTransactionAlias)(st)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Source) > 0 {
		if st.Source, err = unmarshalTransactionPartner(aux.Source); err != nil {
			err = fmt.Errorf(errTemplate, "source", err)
			return
		}
	}
	if len(aux.Receiver) > 0 {
		if st.Receiver, err = unmarshalTransactionPartner(aux.Receiver); err != nil {
			err = fmt.Errorf(errTemplate, "receiver", err)
			return
		}
	}

	return
}

// StarTransactions Содержит список транзакций Telegram Stars.
type StarTransactions struct {
	// Transactions Список транзакций.
	Transactions []StarTransaction `json:"transactions"`
}
