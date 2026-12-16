package types

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Шаблон ошибки неизвестного значения дискриминатора union-типа.
const errTemplateUnionValue = "union-тип %s: неизвестное значение дискриминатора %q."

// Шаблон ошибки отсутствия известных ключей union-объекта.
const errTemplateUnionKey = "union-тип %s: не найдено ни одного известного ключа объекта."

// Разбор union-значения со строковым дискриминатором.
//
//goland:noinspection GoErrorStringFormat
func unmarshalUnion[T any](family, field string, data []byte, variants map[string]func() T) (ret T, err error) {
	var (
		probe  map[string]json.RawMessage
		raw    json.RawMessage
		value  string
		create func() T
		ok     bool
	)

	if err = json.Unmarshal(data, &probe); err != nil {
		return
	}
	if raw = probe[field]; raw == nil {
		err = fmt.Errorf(errTemplateUnionValue, family, "")
		return
	}
	if err = json.Unmarshal(raw, &value); err != nil {
		return
	}
	if create, ok = variants[value]; !ok {
		err = fmt.Errorf(errTemplateUnionValue, family, value)
		return
	}
	ret = create()
	err = json.Unmarshal(data, ret)

	return
}

// Правило разбора union-значения по наличию ключа JSON-объекта.
type unionKeyRule[T any] struct {
	// key Ключ JSON-объекта, определяющий вариант.
	key string
	// create Конструктор варианта.
	create func() T
}

// Разбор union-значения по наличию ключей JSON-объекта.
//
//goland:noinspection GoErrorStringFormat
func unmarshalUnionByKey[T any](family string, data []byte, rules []unionKeyRule[T]) (ret T, err error) {
	var (
		probe map[string]json.RawMessage
		rule  unionKeyRule[T]
		n     int
	)

	if err = json.Unmarshal(data, &probe); err != nil {
		return
	}
	for n = range rules {
		rule = rules[n]
		if probe[rule.key] != nil {
			ret = rule.create()
			err = json.Unmarshal(data, ret)
			return
		}
	}
	err = fmt.Errorf(errTemplateUnionKey, family)

	return
}

// ChatMember Участник чата — union-тип с дискриминацией по полю status.
type ChatMember interface{ chatMemberUnion() }

// Маркер-методы вариантов участника чата.
func (ChatMemberOwner) chatMemberUnion()         {}
func (ChatMemberAdministrator) chatMemberUnion() {}
func (ChatMemberMember) chatMemberUnion()        {}
func (ChatMemberRestricted) chatMemberUnion()    {}
func (ChatMemberLeft) chatMemberUnion()          {}
func (ChatMemberBanned) chatMemberUnion()        {}

// Таблица вариантов участника чата по значению поля status.
var chatMemberVariants = map[string]func() ChatMember{
	"creator":       func() ChatMember { return &ChatMemberOwner{} },
	"administrator": func() ChatMember { return &ChatMemberAdministrator{} },
	"member":        func() ChatMember { return &ChatMemberMember{} },
	"restricted":    func() ChatMember { return &ChatMemberRestricted{} },
	"left":          func() ChatMember { return &ChatMemberLeft{} },
	"kicked":        func() ChatMember { return &ChatMemberBanned{} },
}

// Десериализация участника чата по полю status.
func unmarshalChatMember(data []byte) (ret ChatMember, err error) {
	return unmarshalUnion("ChatMember", "status", data, chatMemberVariants)
}

// UnmarshalChatMember Десериализация участника чата по полю status из
// JSON-объекта; применяется для разбора ответов методов Bot API вне пакета
// types.
func UnmarshalChatMember(data []byte) (ret ChatMember, err error) {
	return unmarshalChatMember(data)
}

// ReactionType Тип реакции — union-тип с дискриминацией по полю type.
type ReactionType interface{ reactionTypeUnion() }

// Маркер-методы вариантов типа реакции.
func (ReactionTypeEmoji) reactionTypeUnion()       {}
func (ReactionTypeCustomEmoji) reactionTypeUnion() {}
func (ReactionTypePaid) reactionTypeUnion()        {}

// Таблица вариантов типа реакции по значению поля type.
var reactionTypeVariants = map[string]func() ReactionType{
	"emoji":        func() ReactionType { return &ReactionTypeEmoji{} },
	"custom_emoji": func() ReactionType { return &ReactionTypeCustomEmoji{} },
	"paid":         func() ReactionType { return &ReactionTypePaid{} },
}

// Десериализация типа реакции по полю type.
func unmarshalReactionType(data []byte) (ret ReactionType, err error) {
	return unmarshalUnion("ReactionType", "type", data, reactionTypeVariants)
}

// MessageOrigin Происхождение сообщения — union-тип с дискриминацией по полю type.
type MessageOrigin interface{ messageOriginUnion() }

// Маркер-методы вариантов происхождения сообщения.
func (MessageOriginUser) messageOriginUnion()       {}
func (MessageOriginHiddenUser) messageOriginUnion() {}
func (MessageOriginChat) messageOriginUnion()       {}
func (MessageOriginChannel) messageOriginUnion()    {}

// Таблица вариантов происхождения сообщения по значению поля type.
var messageOriginVariants = map[string]func() MessageOrigin{
	"user":        func() MessageOrigin { return &MessageOriginUser{} },
	"hidden_user": func() MessageOrigin { return &MessageOriginHiddenUser{} },
	"chat":        func() MessageOrigin { return &MessageOriginChat{} },
	"channel":     func() MessageOrigin { return &MessageOriginChannel{} },
}

// Десериализация происхождения сообщения по полю type.
func unmarshalMessageOrigin(data []byte) (ret MessageOrigin, err error) {
	return unmarshalUnion("MessageOrigin", "type", data, messageOriginVariants)
}

// PaidMedia Купленный медиаконтент — union-тип с дискриминацией по полю type.
type PaidMedia interface{ paidMediaUnion() }

// Маркер-методы вариантов купленного медиаконтента.
func (PaidMediaPreview) paidMediaUnion()   {}
func (PaidMediaPhoto) paidMediaUnion()     {}
func (PaidMediaVideo) paidMediaUnion()     {}
func (PaidMediaLivePhoto) paidMediaUnion() {}

// Таблица вариантов купленного медиаконтента по значению поля type.
var paidMediaVariants = map[string]func() PaidMedia{
	"preview":    func() PaidMedia { return &PaidMediaPreview{} },
	"photo":      func() PaidMedia { return &PaidMediaPhoto{} },
	"video":      func() PaidMedia { return &PaidMediaVideo{} },
	"live_photo": func() PaidMedia { return &PaidMediaLivePhoto{} },
}

// Десериализация купленного медиаконтента по полю type.
func unmarshalPaidMedia(data []byte) (ret PaidMedia, err error) {
	return unmarshalUnion("PaidMedia", "type", data, paidMediaVariants)
}

// BackgroundFill Заливка фона — union-тип с дискриминацией по полю type.
type BackgroundFill interface{ backgroundFillUnion() }

// Маркер-методы вариантов заливки фона.
func (BackgroundFillSolid) backgroundFillUnion()            {}
func (BackgroundFillGradient) backgroundFillUnion()         {}
func (BackgroundFillFreeformGradient) backgroundFillUnion() {}

// Таблица вариантов заливки фона по значению поля type.
var backgroundFillVariants = map[string]func() BackgroundFill{
	"solid":             func() BackgroundFill { return &BackgroundFillSolid{} },
	"gradient":          func() BackgroundFill { return &BackgroundFillGradient{} },
	"freeform_gradient": func() BackgroundFill { return &BackgroundFillFreeformGradient{} },
}

// Десериализация заливки фона по полю type.
func unmarshalBackgroundFill(data []byte) (ret BackgroundFill, err error) {
	return unmarshalUnion("BackgroundFill", "type", data, backgroundFillVariants)
}

// BackgroundType Тип фона чата — union-тип с дискриминацией по полю type.
type BackgroundType interface{ backgroundTypeUnion() }

// Маркер-методы вариантов типа фона чата.
//
//goland:noinspection GoMixedReceiverTypes
func (BackgroundTypeFill) backgroundTypeUnion()      {}
func (BackgroundTypeWallpaper) backgroundTypeUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (BackgroundTypePattern) backgroundTypeUnion()   {}
func (BackgroundTypeChatTheme) backgroundTypeUnion() {}

// Таблица вариантов типа фона чата по значению поля type.
var backgroundTypeVariants = map[string]func() BackgroundType{
	"fill":       func() BackgroundType { return &BackgroundTypeFill{} },
	"wallpaper":  func() BackgroundType { return &BackgroundTypeWallpaper{} },
	"pattern":    func() BackgroundType { return &BackgroundTypePattern{} },
	"chat_theme": func() BackgroundType { return &BackgroundTypeChatTheme{} },
}

// Десериализация типа фона чата по полю type.
func unmarshalBackgroundType(data []byte) (ret BackgroundType, err error) {
	return unmarshalUnion("BackgroundType", "type", data, backgroundTypeVariants)
}

// BotCommandScope Область действия команд бота — union-тип с дискриминацией по полю type.
type BotCommandScope interface{ botCommandScopeUnion() }

// Маркер-методы вариантов области действия команд.
func (BotCommandScopeDefault) botCommandScopeUnion()               {}
func (BotCommandScopeAllPrivateChats) botCommandScopeUnion()       {}
func (BotCommandScopeAllGroupChats) botCommandScopeUnion()         {}
func (BotCommandScopeAllChatAdministrators) botCommandScopeUnion() {}
func (BotCommandScopeChat) botCommandScopeUnion()                  {}
func (BotCommandScopeChatAdministrators) botCommandScopeUnion()    {}
func (BotCommandScopeChatMember) botCommandScopeUnion()            {}

// Таблица вариантов области действия команд по значению поля type.
var botCommandScopeVariants = map[string]func() BotCommandScope{
	"default":                 func() BotCommandScope { return &BotCommandScopeDefault{} },
	"all_private_chats":       func() BotCommandScope { return &BotCommandScopeAllPrivateChats{} },
	"all_group_chats":         func() BotCommandScope { return &BotCommandScopeAllGroupChats{} },
	"all_chat_administrators": func() BotCommandScope { return &BotCommandScopeAllChatAdministrators{} },
	"chat":                    func() BotCommandScope { return &BotCommandScopeChat{} },
	"chat_administrators":     func() BotCommandScope { return &BotCommandScopeChatAdministrators{} },
	"chat_member":             func() BotCommandScope { return &BotCommandScopeChatMember{} },
}

// Десериализация области действия команд по полю type.
func unmarshalBotCommandScope(data []byte) (ret BotCommandScope, err error) {
	return unmarshalUnion("BotCommandScope", "type", data, botCommandScopeVariants)
}

// InlineQueryResult Результат встроенного запроса — union-тип с дискриминацией по полю type.
type InlineQueryResult interface{ inlineQueryResultUnion() }

// Маркер-методы вариантов результата встроенного запроса.
//
//goland:noinspection GoMixedReceiverTypes
func (InlineQueryResultArticle) inlineQueryResultUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (InlineQueryResultPhoto) inlineQueryResultUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (InlineQueryResultGif) inlineQueryResultUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (InlineQueryResultMpeg4Gif) inlineQueryResultUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (InlineQueryResultVideo) inlineQueryResultUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (InlineQueryResultAudio) inlineQueryResultUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (InlineQueryResultVoice) inlineQueryResultUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (InlineQueryResultDocument) inlineQueryResultUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (InlineQueryResultLocation) inlineQueryResultUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (InlineQueryResultVenue) inlineQueryResultUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (InlineQueryResultContact) inlineQueryResultUnion() {}
func (InlineQueryResultGame) inlineQueryResultUnion()    {}

//goland:noinspection GoMixedReceiverTypes
func (InlineQueryResultCachedPhoto) inlineQueryResultUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (InlineQueryResultCachedGif) inlineQueryResultUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (InlineQueryResultCachedMpeg4Gif) inlineQueryResultUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (InlineQueryResultCachedSticker) inlineQueryResultUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (InlineQueryResultCachedDocument) inlineQueryResultUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (InlineQueryResultCachedVideo) inlineQueryResultUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (InlineQueryResultCachedVoice) inlineQueryResultUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (InlineQueryResultCachedAudio) inlineQueryResultUnion() {}

// Таблица вариантов результата встроенного запроса по полю type.
var inlineQueryResultVariants = map[string]func() InlineQueryResult{
	"article":   func() InlineQueryResult { return &InlineQueryResultArticle{} },
	"photo":     func() InlineQueryResult { return &InlineQueryResultPhoto{} },
	"gif":       func() InlineQueryResult { return &InlineQueryResultGif{} },
	"mpeg4_gif": func() InlineQueryResult { return &InlineQueryResultMpeg4Gif{} },
	"video":     func() InlineQueryResult { return &InlineQueryResultVideo{} },
	"audio":     func() InlineQueryResult { return &InlineQueryResultAudio{} },
	"voice":     func() InlineQueryResult { return &InlineQueryResultVoice{} },
	"document":  func() InlineQueryResult { return &InlineQueryResultDocument{} },
	"location":  func() InlineQueryResult { return &InlineQueryResultLocation{} },
	"venue":     func() InlineQueryResult { return &InlineQueryResultVenue{} },
	"contact":   func() InlineQueryResult { return &InlineQueryResultContact{} },
	"game":      func() InlineQueryResult { return &InlineQueryResultGame{} },
	"sticker":   func() InlineQueryResult { return &InlineQueryResultCachedSticker{} },
	// Кэшированные варианты имеют те же значения type, что и обычные.
	// Разбор кэшированных вариантов выполняется методом отправки в пакете bot.
}

// Десериализация результата встроенного запроса по полю type.
// Замечание: кэшированные варианты неотличимы по дискриминатору и разбираются
// как соответствующие обычные варианты; для отправки используйте пакет bot.
func unmarshalInlineQueryResult(data []byte) (ret InlineQueryResult, err error) {
	return unmarshalUnion("InlineQueryResult", "type", data, inlineQueryResultVariants)
}

// InputMedia Медиаконтент для отправки — union-тип с дискриминацией по полю type.
type InputMedia interface{ inputMediaUnion() }

// Маркер-методы вариантов медиаконтента для отправки.
func (InputMediaPhoto) inputMediaUnion()     {}
func (InputMediaVideo) inputMediaUnion()     {}
func (InputMediaAnimation) inputMediaUnion() {}
func (InputMediaAudio) inputMediaUnion()     {}
func (InputMediaDocument) inputMediaUnion()  {}
func (InputMediaVoiceNote) inputMediaUnion() {}
func (InputMediaLivePhoto) inputMediaUnion() {}
func (InputMediaLocation) inputMediaUnion()  {}
func (InputMediaVenue) inputMediaUnion()     {}
func (InputMediaLink) inputMediaUnion()      {}
func (InputMediaSticker) inputMediaUnion()   {}

// Таблица вариантов медиаконтента по значению поля type.
var inputMediaVariants = map[string]func() InputMedia{
	"photo":      func() InputMedia { return &InputMediaPhoto{} },
	"video":      func() InputMedia { return &InputMediaVideo{} },
	"animation":  func() InputMedia { return &InputMediaAnimation{} },
	"audio":      func() InputMedia { return &InputMediaAudio{} },
	"document":   func() InputMedia { return &InputMediaDocument{} },
	"voice_note": func() InputMedia { return &InputMediaVoiceNote{} },
	"live_photo": func() InputMedia { return &InputMediaLivePhoto{} },
	"location":   func() InputMedia { return &InputMediaLocation{} },
	"venue":      func() InputMedia { return &InputMediaVenue{} },
	"link":       func() InputMedia { return &InputMediaLink{} },
	"sticker":    func() InputMedia { return &InputMediaSticker{} },
}

// Десериализация медиаконтента по полю type.
func unmarshalInputMedia(data []byte) (ret InputMedia, err error) {
	return unmarshalUnion("InputMedia", "type", data, inputMediaVariants)
}

// OwnedGift Подарок владельца — union-тип с дискриминацией по полю type.
type OwnedGift interface{ ownedGiftUnion() }

// Маркер-методы вариантов подарка владельца.
func (OwnedGiftRegular) ownedGiftUnion() {}
func (OwnedGiftUnique) ownedGiftUnion()  {}

// Таблица вариантов подарка владельца по значению поля type.
var ownedGiftVariants = map[string]func() OwnedGift{
	"regular": func() OwnedGift { return &OwnedGiftRegular{} },
	"unique":  func() OwnedGift { return &OwnedGiftUnique{} },
}

// Десериализация подарка владельца по полю type.
func unmarshalOwnedGift(data []byte) (ret OwnedGift, err error) {
	return unmarshalUnion("OwnedGift", "type", data, ownedGiftVariants)
}

// TransactionPartner Партнёр транзакции звёзд — union-тип с дискриминацией по полю type.
type TransactionPartner interface{ transactionPartnerUnion() }

// Маркер-методы вариантов партнёра транзакции.
//
//goland:noinspection GoMixedReceiverTypes
func (TransactionPartnerUser) transactionPartnerUnion()             {}
func (TransactionPartnerChat) transactionPartnerUnion()             {}
func (TransactionPartnerAffiliateProgram) transactionPartnerUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (TransactionPartnerFragment) transactionPartnerUnion()    {}
func (TransactionPartnerTelegramAds) transactionPartnerUnion() {}
func (TransactionPartnerTelegramApi) transactionPartnerUnion() {}
func (TransactionPartnerOther) transactionPartnerUnion()       {}

// Таблица вариантов партнёра транзакции по полю type.
var transactionPartnerVariants = map[string]func() TransactionPartner{
	"user":              func() TransactionPartner { return &TransactionPartnerUser{} },
	"chat":              func() TransactionPartner { return &TransactionPartnerChat{} },
	"affiliate_program": func() TransactionPartner { return &TransactionPartnerAffiliateProgram{} },
	"fragment":          func() TransactionPartner { return &TransactionPartnerFragment{} },
	"telegram_ads":      func() TransactionPartner { return &TransactionPartnerTelegramAds{} },
	"telegram_api":      func() TransactionPartner { return &TransactionPartnerTelegramApi{} },
	"other":             func() TransactionPartner { return &TransactionPartnerOther{} },
}

// Десериализация партнёра транзакции по полю type.
func unmarshalTransactionPartner(data []byte) (ret TransactionPartner, err error) {
	return unmarshalUnion("TransactionPartner", "type", data, transactionPartnerVariants)
}

// MenuButton Кнопка меню — union-тип с дискриминацией по полю type.
type MenuButton interface{ menuButtonUnion() }

// Маркер-методы вариантов кнопки меню.
func (MenuButtonCommands) menuButtonUnion() {}
func (MenuButtonWebApp) menuButtonUnion()   {}
func (MenuButtonDefault) menuButtonUnion()  {}

// Таблица вариантов кнопки меню по значению поля type.
var menuButtonVariants = map[string]func() MenuButton{
	"commands": func() MenuButton { return &MenuButtonCommands{} },
	"web_app":  func() MenuButton { return &MenuButtonWebApp{} },
	"default":  func() MenuButton { return &MenuButtonDefault{} },
}

// Десериализация кнопки меню по полю type.
func unmarshalMenuButton(data []byte) (ret MenuButton, err error) {
	return unmarshalUnion("MenuButton", "type", data, menuButtonVariants)
}

// UnmarshalMenuButton Десериализация кнопки меню по полю type из
// JSON-объекта; применяется для разбора ответов методов Bot API вне пакета
// types.
func UnmarshalMenuButton(data []byte) (ret MenuButton, err error) {
	return unmarshalMenuButton(data)
}

// ChatBoostSource Источник буста чата — union-тип с дискриминацией по полю source.
type ChatBoostSource interface{ chatBoostSourceUnion() }

// Маркер-методы вариантов источника буста чата.
func (ChatBoostSourcePremium) chatBoostSourceUnion()  {}
func (ChatBoostSourceGiftCode) chatBoostSourceUnion() {}
func (ChatBoostSourceGiveaway) chatBoostSourceUnion() {}

// Таблица вариантов источника буста по значению поля source.
var chatBoostSourceVariants = map[string]func() ChatBoostSource{
	"premium":   func() ChatBoostSource { return &ChatBoostSourcePremium{} },
	"gift_code": func() ChatBoostSource { return &ChatBoostSourceGiftCode{} },
	"giveaway":  func() ChatBoostSource { return &ChatBoostSourceGiveaway{} },
}

// Десериализация источника буста чата по полю source.
func unmarshalChatBoostSource(data []byte) (ret ChatBoostSource, err error) {
	return unmarshalUnion("ChatBoostSource", "source", data, chatBoostSourceVariants)
}

// InputStoryContent Контент истории для отправки — union-тип с дискриминацией по полю type.
type InputStoryContent interface{ inputStoryContentUnion() }

// Маркер-методы вариантов контента истории.
func (InputStoryContentPhoto) inputStoryContentUnion() {}
func (InputStoryContentVideo) inputStoryContentUnion() {}

// Таблица вариантов контента истории по значению поля type.
var inputStoryContentVariants = map[string]func() InputStoryContent{
	"photo": func() InputStoryContent { return &InputStoryContentPhoto{} },
	"video": func() InputStoryContent { return &InputStoryContentVideo{} },
}

// Десериализация контента истории по полю type.
func unmarshalInputStoryContent(data []byte) (ret InputStoryContent, err error) {
	return unmarshalUnion("InputStoryContent", "type", data, inputStoryContentVariants)
}

// InputProfilePhoto Фото профиля для установки — union-тип с дискриминацией по полю type.
type InputProfilePhoto interface{ inputProfilePhotoUnion() }

// Маркер-методы вариантов фото профиля.
func (InputProfilePhotoStatic) inputProfilePhotoUnion()   {}
func (InputProfilePhotoAnimated) inputProfilePhotoUnion() {}

// Таблица вариантов фото профиля по значению поля type.
var inputProfilePhotoVariants = map[string]func() InputProfilePhoto{
	"static":   func() InputProfilePhoto { return &InputProfilePhotoStatic{} },
	"animated": func() InputProfilePhoto { return &InputProfilePhotoAnimated{} },
}

// Десериализация фото профиля по полю type.
func unmarshalInputProfilePhoto(data []byte) (ret InputProfilePhoto, err error) {
	return unmarshalUnion("InputProfilePhoto", "type", data, inputProfilePhotoVariants)
}

// InputPaidMedia Платный медиаконтент для отправки — union-тип с дискриминацией по полю type.
type InputPaidMedia interface{ inputPaidMediaUnion() }

// Маркер-методы вариантов платного медиаконтента.
func (InputPaidMediaPhoto) inputPaidMediaUnion()     {}
func (InputPaidMediaVideo) inputPaidMediaUnion()     {}
func (InputPaidMediaLivePhoto) inputPaidMediaUnion() {}

// Таблица вариантов платного медиаконтента по значению поля type.
var inputPaidMediaVariants = map[string]func() InputPaidMedia{
	"photo":      func() InputPaidMedia { return &InputPaidMediaPhoto{} },
	"video":      func() InputPaidMedia { return &InputPaidMediaVideo{} },
	"live_photo": func() InputPaidMedia { return &InputPaidMediaLivePhoto{} },
}

// Десериализация платного медиаконтента по полю type.
func unmarshalInputPaidMedia(data []byte) (ret InputPaidMedia, err error) {
	return unmarshalUnion("InputPaidMedia", "type", data, inputPaidMediaVariants)
}

// RevenueWithdrawalState Состояние вывода дохода — union-тип с дискриминацией по полю type.
type RevenueWithdrawalState interface{ revenueWithdrawalStateUnion() }

// Маркер-методы вариантов состояния вывода дохода.
func (RevenueWithdrawalStatePending) revenueWithdrawalStateUnion()   {}
func (RevenueWithdrawalStateSucceeded) revenueWithdrawalStateUnion() {}
func (RevenueWithdrawalStateFailed) revenueWithdrawalStateUnion()    {}

// Таблица вариантов состояния вывода дохода по полю type.
var revenueWithdrawalStateVariants = map[string]func() RevenueWithdrawalState{
	"pending":   func() RevenueWithdrawalState { return &RevenueWithdrawalStatePending{} },
	"succeeded": func() RevenueWithdrawalState { return &RevenueWithdrawalStateSucceeded{} },
	"failed":    func() RevenueWithdrawalState { return &RevenueWithdrawalStateFailed{} },
}

// Десериализация состояния вывода дохода по полю type.
func unmarshalRevenueWithdrawalState(data []byte) (ret RevenueWithdrawalState, err error) {
	return unmarshalUnion("RevenueWithdrawalState", "type", data, revenueWithdrawalStateVariants)
}

// StoryAreaType Область истории — union-тип с дискриминацией по полю type.
type StoryAreaType interface{ storyAreaTypeUnion() }

// Маркер-методы вариантов области истории.
func (StoryAreaTypeLocation) storyAreaTypeUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (StoryAreaTypeSuggestedReaction) storyAreaTypeUnion() {}
func (StoryAreaTypeLink) storyAreaTypeUnion()              {}
func (StoryAreaTypeWeather) storyAreaTypeUnion()           {}
func (StoryAreaTypeUniqueGift) storyAreaTypeUnion()        {}

// Таблица вариантов области истории по значению поля type.
var storyAreaTypeVariants = map[string]func() StoryAreaType{
	"location":           func() StoryAreaType { return &StoryAreaTypeLocation{} },
	"suggested_reaction": func() StoryAreaType { return &StoryAreaTypeSuggestedReaction{} },
	"link":               func() StoryAreaType { return &StoryAreaTypeLink{} },
	"weather":            func() StoryAreaType { return &StoryAreaTypeWeather{} },
	"unique_gift":        func() StoryAreaType { return &StoryAreaTypeUniqueGift{} },
}

// Десериализации области истории по полю type.
func unmarshalStoryAreaType(data []byte) (ret StoryAreaType, err error) {
	return unmarshalUnion("StoryAreaType", "type", data, storyAreaTypeVariants)
}

// RichText Форматированный текст — union-тип: значением может быть строка
// обычного текста, массив элементов RichTextArray или типизированный
// объект с дискриминацией по полю type.
type RichText interface{ richTextUnion() }

// Маркер-методы вариантов форматированного текста.
func (RichTextText) richTextUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichTextBold) richTextUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichTextItalic) richTextUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichTextUnderline) richTextUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichTextStrikethrough) richTextUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichTextSpoiler) richTextUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichTextDateTime) richTextUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichTextTextMention) richTextUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichTextSubscript) richTextUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichTextSuperscript) richTextUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichTextMarked) richTextUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichTextCode) richTextUnion()                   {}
func (RichTextCustomEmoji) richTextUnion()            {}
func (RichTextMathematicalExpression) richTextUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichTextURL) richTextUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichTextEmailAddress) richTextUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichTextPhoneNumber) richTextUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichTextBankCardNumber) richTextUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichTextTonAddress) richTextUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichTextMention) richTextUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichTextHashtag) richTextUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichTextCashtag) richTextUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichTextBotCommand) richTextUnion() {}
func (RichTextButton) richTextUnion()     {}
func (RichTextAnchor) richTextUnion()     {}

//goland:noinspection GoMixedReceiverTypes
func (RichTextAnchorLink) richTextUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichTextReference) richTextUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichTextReferenceLink) richTextUnion() {}

// Таблица вариантов форматированного текста паспорта по полю type.
var richTextVariants = map[string]func() RichText{
	"text":                    func() RichText { return &RichTextText{} },
	"bold":                    func() RichText { return &RichTextBold{} },
	"italic":                  func() RichText { return &RichTextItalic{} },
	"underline":               func() RichText { return &RichTextUnderline{} },
	"strikethrough":           func() RichText { return &RichTextStrikethrough{} },
	"spoiler":                 func() RichText { return &RichTextSpoiler{} },
	"date_time":               func() RichText { return &RichTextDateTime{} },
	"text_mention":            func() RichText { return &RichTextTextMention{} },
	"subscript":               func() RichText { return &RichTextSubscript{} },
	"superscript":             func() RichText { return &RichTextSuperscript{} },
	"marked":                  func() RichText { return &RichTextMarked{} },
	"code":                    func() RichText { return &RichTextCode{} },
	"custom_emoji":            func() RichText { return &RichTextCustomEmoji{} },
	"mathematical_expression": func() RichText { return &RichTextMathematicalExpression{} },
	"url":                     func() RichText { return &RichTextURL{} },
	"email_address":           func() RichText { return &RichTextEmailAddress{} },
	"phone_number":            func() RichText { return &RichTextPhoneNumber{} },
	"bank_card_number":        func() RichText { return &RichTextBankCardNumber{} },
	"ton_address":             func() RichText { return &RichTextTonAddress{} },
	"mention":                 func() RichText { return &RichTextMention{} },
	"hashtag":                 func() RichText { return &RichTextHashtag{} },
	"cashtag":                 func() RichText { return &RichTextCashtag{} },
	"bot_command":             func() RichText { return &RichTextBotCommand{} },
	"button":                  func() RichText { return &RichTextButton{} },
	"anchor":                  func() RichText { return &RichTextAnchor{} },
	"anchor_link":             func() RichText { return &RichTextAnchorLink{} },
	"reference":               func() RichText { return &RichTextReference{} },
	"reference_link":          func() RichText { return &RichTextReferenceLink{} },
}

// Десериализация форматированного текста: по спецификации Bot API значение
// RichText — строка обычного текста, массив элементов RichText или
// типизированный объект с дискриминатором type.
//
//goland:noinspection GoErrorStringFormat
func unmarshalRichText(data []byte) (ret RichText, err error) {
	var (
		trimmed = bytes.TrimSpace(data)
	)

	switch {
	case len(trimmed) == 0:
		err = fmt.Errorf(errTemplateUnionValue, "RichText", "")
	case trimmed[0] == '"':
		// Строка — обычный текст без типизированной обёртки.
		var text RichTextText

		if err = json.Unmarshal(trimmed, &text.Text); err != nil {
			return
		}
		text.Type = "text"
		ret = &text
	case trimmed[0] == '[':
		// Массив элементов форматированного текста.
		var list RichTextArray

		if err = json.Unmarshal(trimmed, &list); err != nil {
			return
		}
		ret = list
	default:
		ret, err = unmarshalUnion("RichText", "type", trimmed, richTextVariants)
	}

	return
}

// Список типов вариантов блока форматированного текста.
// Маркер-методы вариантов блока форматированного текста.
//
//goland:noinspection GoMixedReceiverTypes
func (RichBlockParagraph) richBlockUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichBlockSectionHeading) richBlockUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichBlockPreformatted) richBlockUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichBlockFooter) richBlockUnion()                 {}
func (RichBlockDivider) richBlockUnion()                {}
func (RichBlockMathematicalExpression) richBlockUnion() {}
func (RichBlockAnchor) richBlockUnion()                 {}
func (RichBlockList) richBlockUnion()                   {}

//goland:noinspection GoMixedReceiverTypes
func (RichBlockBlockQuotation) richBlockUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichBlockExpandableBlockQuotation) richBlockUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichBlockPullQuotation) richBlockUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichBlockCollage) richBlockUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichBlockSlideshow) richBlockUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichBlockTable) richBlockUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (RichBlockDetails) richBlockUnion()   {}
func (RichBlockMap) richBlockUnion()       {}
func (RichBlockButtons) richBlockUnion()   {}
func (RichBlockAnimation) richBlockUnion() {}
func (RichBlockAudio) richBlockUnion()     {}
func (RichBlockDocument) richBlockUnion()  {}
func (RichBlockPhoto) richBlockUnion()     {}
func (RichBlockVideo) richBlockUnion()     {}
func (RichBlockVoiceNote) richBlockUnion() {}

//goland:noinspection DuplicatedCode
func (RichBlockThinking) richBlockUnion() {}

// Таблица вариантов блока форматированного текста по полю type.
//
//goland:noinspection DuplicatedCode
var richBlockVariants = map[string]func() RichBlock{
	"paragraph":               func() RichBlock { return &RichBlockParagraph{} },
	"heading":                 func() RichBlock { return &RichBlockSectionHeading{} },
	"pre":                     func() RichBlock { return &RichBlockPreformatted{} },
	"footer":                  func() RichBlock { return &RichBlockFooter{} },
	"divider":                 func() RichBlock { return &RichBlockDivider{} },
	"mathematical_expression": func() RichBlock { return &RichBlockMathematicalExpression{} },
	"anchor":                  func() RichBlock { return &RichBlockAnchor{} },
	"list":                    func() RichBlock { return &RichBlockList{} },
	"blockquote":              func() RichBlock { return &RichBlockBlockQuotation{} },
	"expandable_blockquote":   func() RichBlock { return &RichBlockExpandableBlockQuotation{} },
	"pullquote":               func() RichBlock { return &RichBlockPullQuotation{} },
	"collage":                 func() RichBlock { return &RichBlockCollage{} },
	"slideshow":               func() RichBlock { return &RichBlockSlideshow{} },
	"table":                   func() RichBlock { return &RichBlockTable{} },
	"details":                 func() RichBlock { return &RichBlockDetails{} },
	"map":                     func() RichBlock { return &RichBlockMap{} },
	"buttons":                 func() RichBlock { return &RichBlockButtons{} },
	"animation":               func() RichBlock { return &RichBlockAnimation{} },
	"audio":                   func() RichBlock { return &RichBlockAudio{} },
	"document":                func() RichBlock { return &RichBlockDocument{} },
	"photo":                   func() RichBlock { return &RichBlockPhoto{} },
	"video":                   func() RichBlock { return &RichBlockVideo{} },
	"voice_note":              func() RichBlock { return &RichBlockVoiceNote{} },
	"thinking":                func() RichBlock { return &RichBlockThinking{} },
}

// RichBlock Блок форматированного текста паспорта — union-тип с дискриминацией по полю type.
type RichBlock interface{ richBlockUnion() }

// Десериализация блока форматированного текста по полю type.
func unmarshalRichBlock(data []byte) (ret RichBlock, err error) {
	return unmarshalUnion("RichBlock", "type", data, richBlockVariants)
}

// InputRichBlock Блок форматированного текста для отправки — union-тип с дискриминацией по полю type.
type InputRichBlock interface{ inputRichBlockUnion() }

// Маркер-методы вариантов блока форматированного текста для отправки.
//
//goland:noinspection GoMixedReceiverTypes
func (InputRichBlockParagraph) inputRichBlockUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (InputRichBlockSectionHeading) inputRichBlockUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (InputRichBlockPreformatted) inputRichBlockUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (InputRichBlockFooter) inputRichBlockUnion()                 {}
func (InputRichBlockDivider) inputRichBlockUnion()                {}
func (InputRichBlockMathematicalExpression) inputRichBlockUnion() {}
func (InputRichBlockAnchor) inputRichBlockUnion()                 {}
func (InputRichBlockList) inputRichBlockUnion()                   {}

//goland:noinspection GoMixedReceiverTypes
func (InputRichBlockBlockQuotation) inputRichBlockUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (InputRichBlockExpandableBlockQuotation) inputRichBlockUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (InputRichBlockPullQuotation) inputRichBlockUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (InputRichBlockCollage) inputRichBlockUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (InputRichBlockSlideshow) inputRichBlockUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (InputRichBlockTable) inputRichBlockUnion() {}

//goland:noinspection GoMixedReceiverTypes
func (InputRichBlockDetails) inputRichBlockUnion()   {}
func (InputRichBlockMap) inputRichBlockUnion()       {}
func (InputRichBlockButtons) inputRichBlockUnion()   {}
func (InputRichBlockAnimation) inputRichBlockUnion() {}
func (InputRichBlockAudio) inputRichBlockUnion()     {}
func (InputRichBlockDocument) inputRichBlockUnion()  {}
func (InputRichBlockPhoto) inputRichBlockUnion()     {}
func (InputRichBlockVideo) inputRichBlockUnion()     {}
func (InputRichBlockVoiceNote) inputRichBlockUnion() {}

//goland:noinspection DuplicatedCode,GoMixedReceiverTypes
func (InputRichBlockThinking) inputRichBlockUnion() {}

// Таблица вариантов блока для отправки по значению поля type.
//
//goland:noinspection DuplicatedCode
var inputRichBlockVariants = map[string]func() InputRichBlock{
	"paragraph":               func() InputRichBlock { return &InputRichBlockParagraph{} },
	"heading":                 func() InputRichBlock { return &InputRichBlockSectionHeading{} },
	"pre":                     func() InputRichBlock { return &InputRichBlockPreformatted{} },
	"footer":                  func() InputRichBlock { return &InputRichBlockFooter{} },
	"divider":                 func() InputRichBlock { return &InputRichBlockDivider{} },
	"mathematical_expression": func() InputRichBlock { return &InputRichBlockMathematicalExpression{} },
	"anchor":                  func() InputRichBlock { return &InputRichBlockAnchor{} },
	"list":                    func() InputRichBlock { return &InputRichBlockList{} },
	"blockquote":              func() InputRichBlock { return &InputRichBlockBlockQuotation{} },
	"expandable_blockquote":   func() InputRichBlock { return &InputRichBlockExpandableBlockQuotation{} },
	"pullquote":               func() InputRichBlock { return &InputRichBlockPullQuotation{} },
	"collage":                 func() InputRichBlock { return &InputRichBlockCollage{} },
	"slideshow":               func() InputRichBlock { return &InputRichBlockSlideshow{} },
	"table":                   func() InputRichBlock { return &InputRichBlockTable{} },
	"details":                 func() InputRichBlock { return &InputRichBlockDetails{} },
	"map":                     func() InputRichBlock { return &InputRichBlockMap{} },
	"buttons":                 func() InputRichBlock { return &InputRichBlockButtons{} },
	"animation":               func() InputRichBlock { return &InputRichBlockAnimation{} },
	"audio":                   func() InputRichBlock { return &InputRichBlockAudio{} },
	"document":                func() InputRichBlock { return &InputRichBlockDocument{} },
	"photo":                   func() InputRichBlock { return &InputRichBlockPhoto{} },
	"video":                   func() InputRichBlock { return &InputRichBlockVideo{} },
	"voice_note":              func() InputRichBlock { return &InputRichBlockVoiceNote{} },
	"thinking":                func() InputRichBlock { return &InputRichBlockThinking{} },
}

// Десериализация блока для отправки по полю type.
func unmarshalInputRichBlock(data []byte) (ret InputRichBlock, err error) {
	return unmarshalUnion("InputRichBlock", "type", data, inputRichBlockVariants)
}

// WidgetQueryType Тип виджет-запроса — union-тип с дискриминацией по полю type.
type WidgetQueryType interface{ widgetQueryTypeUnion() }

// Маркер-методы вариантов типа виджет-запроса.
func (WidgetQueryTypeData) widgetQueryTypeUnion()            {}
func (WidgetQueryTypeSignData) widgetQueryTypeUnion()        {}
func (WidgetQueryTypeSentTransaction) widgetQueryTypeUnion() {}

// Таблица вариантов типа виджет-запроса по значению поля type.
var widgetQueryTypeVariants = map[string]func() WidgetQueryType{
	"data":             func() WidgetQueryType { return &WidgetQueryTypeData{} },
	"sign_data":        func() WidgetQueryType { return &WidgetQueryTypeSignData{} },
	"sent_transaction": func() WidgetQueryType { return &WidgetQueryTypeSentTransaction{} },
}

// Десериализация типа виджет-запроса по полю type.
func unmarshalWidgetQueryType(data []byte) (ret WidgetQueryType, err error) {
	return unmarshalUnion("WidgetQueryType", "type", data, widgetQueryTypeVariants)
}

// ChatShareTheme Тема оформления чата — union-тип с дискриминацией по полю type.
type ChatShareTheme interface{ chatShareThemeUnion() }

// Маркер-методы вариантов темы оформления чата.
//
//goland:noinspection GoMixedReceiverTypes
func (ChatShareThemeEmoji) chatShareThemeUnion()      {}
func (ChatShareThemeUniqueGift) chatShareThemeUnion() {}

// Таблица вариантов темы оформления чата по полю type.
var chatShareThemeVariants = map[string]func() ChatShareTheme{
	"emoji":       func() ChatShareTheme { return &ChatShareThemeEmoji{} },
	"unique_gift": func() ChatShareTheme { return &ChatShareThemeUniqueGift{} },
}

// Десериализация темы оформления чата по полю type.
func unmarshalChatShareTheme(data []byte) (ret ChatShareTheme, err error) {
	return unmarshalUnion("ChatShareTheme", "type", data, chatShareThemeVariants)
}

// EmojiType Тип эмодзи — union-тип с дискриминацией по полю type.
type EmojiType interface{ emojiTypeUnion() }

// Маркер-методы вариантов типа эмодзи.
func (EmojiTypeEmoji) emojiTypeUnion()       {}
func (EmojiTypeCustomEmoji) emojiTypeUnion() {}

// Таблица вариантов типа эмодзи по значению поля type.
var emojiTypeVariants = map[string]func() EmojiType{
	"emoji":        func() EmojiType { return &EmojiTypeEmoji{} },
	"custom_emoji": func() EmojiType { return &EmojiTypeCustomEmoji{} },
}

// Десериализация типа эмодзи по полю type.
func unmarshalEmojiType(data []byte) (ret EmojiType, err error) {
	return unmarshalUnion("EmojiType", "type", data, emojiTypeVariants)
}

// InputMessageContent Содержимое сообщения для встроенного режима — union-тип
// без дискриминатора: вариант определяется по наличию ключей объекта.
type InputMessageContent interface{ inputMessageContentUnion() }

// Маркер-методы вариантов содержимого сообщения.
func (InputTextMessageContent) inputMessageContentUnion()     {}
func (InputLocationMessageContent) inputMessageContentUnion() {}
func (InputVenueMessageContent) inputMessageContentUnion()    {}
func (InputContactMessageContent) inputMessageContentUnion()  {}
func (InputInvoiceMessageContent) inputMessageContentUnion()  {}

// Правила разбора содержимого сообщения по наличию ключей.
var inputMessageContentRules = []unionKeyRule[InputMessageContent]{
	{key: "message_text", create: func() InputMessageContent { return &InputTextMessageContent{} }},
	{key: "prices", create: func() InputMessageContent { return &InputInvoiceMessageContent{} }},
	{key: "address", create: func() InputMessageContent { return &InputVenueMessageContent{} }},
	{key: "latitude", create: func() InputMessageContent { return &InputLocationMessageContent{} }},
	{key: "phone_number", create: func() InputMessageContent { return &InputContactMessageContent{} }},
}

// Десериализация содержимого сообщения по наличию ключей.
func unmarshalInputMessageContent(data []byte) (ret InputMessageContent, err error) {
	return unmarshalUnionByKey("InputMessageContent", data, inputMessageContentRules)
}

// PassportElementError Ошибка элемента Telegram Passport — union-тип
// без дискриминатора: вариант определяется по наличию ключей объекта.
type PassportElementError interface{ passportElementErrorUnion() }

// Маркер-методы вариантов ошибки элемента паспорта.
func (PassportElementErrorDataField) passportElementErrorUnion()        {}
func (PassportElementErrorFrontSide) passportElementErrorUnion()        {}
func (PassportElementErrorReverseSide) passportElementErrorUnion()      {}
func (PassportElementErrorSelfie) passportElementErrorUnion()           {}
func (PassportElementErrorFile) passportElementErrorUnion()             {}
func (PassportElementErrorFiles) passportElementErrorUnion()            {}
func (PassportElementErrorTranslationFile) passportElementErrorUnion()  {}
func (PassportElementErrorTranslationFiles) passportElementErrorUnion() {}
func (PassportElementErrorUnspecified) passportElementErrorUnion()      {}

// Правила разбора ошибки элемента паспорта по ключам.
// Внимание: варианты File и TranslationFile в JSON неотличимы — оба разбираются
// как File (TranslationFile используется только при отправке в пакете bot).
var passportElementErrorRules = []unionKeyRule[PassportElementError]{
	{key: "message_hash", create: func() PassportElementError { return &PassportElementErrorUnspecified{} }},
	{key: "field_name", create: func() PassportElementError { return &PassportElementErrorDataField{} }},
	{key: "files", create: func() PassportElementError { return &PassportElementErrorFiles{} }},
	{key: "translation_files", create: func() PassportElementError { return &PassportElementErrorTranslationFiles{} }},
	{key: "selfie", create: func() PassportElementError { return &PassportElementErrorSelfie{} }},
	{key: "front_side", create: func() PassportElementError { return &PassportElementErrorFrontSide{} }},
	{key: "reverse_side", create: func() PassportElementError { return &PassportElementErrorReverseSide{} }},
	{key: "file_path", create: func() PassportElementError { return &PassportElementErrorFile{} }},
}

// Десериализация ошибки элемента паспорта по ключам.
func unmarshalPassportElementError(data []byte) (ret PassportElementError, err error) {
	return unmarshalUnionByKey("PassportElementError", data, passportElementErrorRules)
}

// ReplyMarkup Дополнительные опции интерфейса сообщения — union-тип
// без дискриминатора: вариант определяется по наличию ключей объекта.
type ReplyMarkup interface{ replyMarkupUnion() }

// Маркер-методы вариантов дополнительных опций интерфейса сообщения.
func (InlineKeyboardMarkup) replyMarkupUnion() {}
func (ReplyKeyboardMarkup) replyMarkupUnion()  {}
func (ReplyKeyboardRemove) replyMarkupUnion()  {}
func (ForceReply) replyMarkupUnion()           {}

// Правила разбора опций интерфейса сообщения по наличию ключей.
var replyMarkupRules = []unionKeyRule[ReplyMarkup]{
	{key: "inline_keyboard", create: func() ReplyMarkup { return &InlineKeyboardMarkup{} }},
	{key: "keyboard", create: func() ReplyMarkup { return &ReplyKeyboardMarkup{} }},
	{key: "remove_keyboard", create: func() ReplyMarkup { return &ReplyKeyboardRemove{} }},
	{key: "force_reply", create: func() ReplyMarkup { return &ForceReply{} }},
}

// Десериализация опций интерфейса сообщения по наличию ключей.
func unmarshalReplyMarkup(data []byte) (ret ReplyMarkup, err error) {
	return unmarshalUnionByKey("ReplyMarkup", data, replyMarkupRules)
}

// MaybeInaccessibleMessage Сообщение или недоступное сообщение — union-тип
// без дискриминатора: недоступное сообщение имеет дату равную нулю.
type MaybeInaccessibleMessage interface{ maybeInaccessibleMessageUnion() }

// Маркер-методы вариантов сообщения или недоступного сообщения.
//
//goland:noinspection GoMixedReceiverTypes
func (Message) maybeInaccessibleMessageUnion()             {}
func (InaccessibleMessage) maybeInaccessibleMessageUnion() {}

// Десериализация сообщения: дата 0 означает недоступное сообщение.
func unmarshalMaybeInaccessibleMessage(data []byte) (ret MaybeInaccessibleMessage, err error) {
	var (
		probe struct {
			Date int64 `json:"date"`
		}
	)
	if err = json.Unmarshal(data, &probe); err != nil {
		return
	}
	if probe.Date == 0 {
		var v InaccessibleMessage
		if err = json.Unmarshal(data, &v); err == nil {
			ret = v
		}
		return
	}
	var v Message
	if err = json.Unmarshal(data, &v); err == nil {
		ret = v
	}

	return
}
