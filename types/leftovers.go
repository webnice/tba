package types

import (
	"encoding/json"
	"fmt"
)

// BackgroundFillFreeformGradient Фон — это свободный градиент, который меняется после каждого сообщения в чате.
type BackgroundFillFreeformGradient struct {
	// Type Тип заливки фона, всегда “freeform_gradient”.
	Type string `json:"type"`
	// Colors Список из 3 или 4 базовых цветов, используемых для генерации градиента произвольной формы в формате RGB24.
	Colors []int64 `json:"colors"`
}

// BackgroundFillGradient Фон — это градиентная заливка.
type BackgroundFillGradient struct {
	// Type Тип заливки фона, всегда “gradient”.
	Type string `json:"type"`
	// TopColor Верхний цвет градиента в формате RGB24.
	TopColor int64 `json:"top_color"`
	// BottomColor Нижний цвет градиента в формате RGB24.
	BottomColor int64 `json:"bottom_color"`
	// RotationAngle Угол поворота заливки фона по часовой стрелке в градусах; 0–359.
	RotationAngle int64 `json:"rotation_angle"`
}

// BackgroundFillSolid Фон заливается выбранным цветом.
type BackgroundFillSolid struct {
	// Type Тип заливки фона, всегда “solid”.
	Type string `json:"type"`
	// Color Цвет заливки фона в формате RGB24.
	Color int64 `json:"color"`
}

// BackgroundTypeChatTheme Фон берётся непосредственно из встроенной темы чата.
type BackgroundTypeChatTheme struct {
	// Type Тип фона, всегда “chat_theme”.
	Type string `json:"type"`
	// ThemeName Имя темы чата, обычно это эмодзи.
	ThemeName string `json:"theme_name"`
}

// BackgroundTypeFill Фон автоматически заливается на основе выбранных цветов.
type BackgroundTypeFill struct {
	// Type Тип фона, всегда “fill”.
	Type string `json:"type"`
	// Fill Заливка фона.
	Fill BackgroundFill `json:"fill"`
	// DarkThemeDimming Затемнение фона в тёмных темах в процентах; 0–100.
	DarkThemeDimming int64 `json:"dark_theme_dimming"`
}

// UnmarshalJSON Десериализация объекта BackgroundTypeFill с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (o *BackgroundTypeFill) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "BackgroundTypeFill: не удалось разобрать union-поле %s: %v."

	type backgroundTypeFillAlias BackgroundTypeFill

	var (
		aux = struct {
			Fill json.RawMessage `json:"fill"`
			*backgroundTypeFillAlias
		}{backgroundTypeFillAlias: (*backgroundTypeFillAlias)(o)}
	)

	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Fill) > 0 {
		if o.Fill, err = unmarshalBackgroundFill(aux.Fill); err != nil {
			err = fmt.Errorf(errTemplate, "fill", err)
			return
		}
	}

	return
}

// BackgroundTypePattern Фон — это узор .PNG или .TGV (сжатое подмножество SVG с типом MIME “application/x-tgwallpattern”), который сочетается с заливкой фона, выбранной пользователем.
type BackgroundTypePattern struct {
	// Type Тип фона, всегда “pattern”.
	Type string `json:"type"`
	// Document Документ с шаблоном.
	Document Document `json:"document"`
	// Fill Заливка фона, сочетающаяся с узором.
	Fill BackgroundFill `json:"fill"`
	// Intensity Интенсивность узора при показе поверх залитого фона; 0–100.
	Intensity int64 `json:"intensity"`
	// IsInverted True , если заливку фона следует применять только к самому узору. В этом случае все остальные пиксели чёрные. Только для тёмных тем.
	IsInverted bool `json:"is_inverted,omitempty"`
	// IsMoving True , если фон слегка перемещается при наклоне устройства.
	IsMoving bool `json:"is_moving,omitempty"`
}

// UnmarshalJSON Десериализация объекта BackgroundTypePattern с union-полями.
//
//goland:noinspection DuplicatedCode,GoMixedReceiverTypes,GoErrorStringFormat
func (o *BackgroundTypePattern) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "BackgroundTypePattern: не удалось разобрать union-поле %s: %v."

	type backgroundTypePatternAlias BackgroundTypePattern

	var (
		aux = struct {
			Fill json.RawMessage `json:"fill"`
			*backgroundTypePatternAlias
		}{backgroundTypePatternAlias: (*backgroundTypePatternAlias)(o)}
	)

	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Fill) > 0 {
		if o.Fill, err = unmarshalBackgroundFill(aux.Fill); err != nil {
			err = fmt.Errorf(errTemplate, "fill", err)
			return
		}
	}

	return
}

// BackgroundTypeWallpaper Фон — это обои в формате JPEG.
type BackgroundTypeWallpaper struct {
	// Type Тип фона, всегда “wallpaper”.
	Type string `json:"type"`
	// Document Документ с обоями.
	Document Document `json:"document"`
	// DarkThemeDimming Затемнение фона в тёмных темах в процентах; 0–100.
	DarkThemeDimming int64 `json:"dark_theme_dimming"`
	// IsBlurred Истина, если обои уменьшены до квадрата 450x450, а затем размыты бокс-блюром с радиусом 12.
	IsBlurred bool `json:"is_blurred,omitempty"`
	// IsMoving True , если фон слегка перемещается при наклоне устройства.
	IsMoving bool `json:"is_moving,omitempty"`
}

// BotAccessSettings Этот объект описывает настройки доступа бота.
type BotAccessSettings struct {
	// IsAccessRestricted True , если доступ к боту имеют только выбранные пользователи. Владелец бота всегда имеет доступ.
	IsAccessRestricted bool `json:"is_access_restricted"`
	// AddedUsers Список других пользователей, имеющих доступ к боту, если доступ ограничен.
	AddedUsers []User `json:"added_users,omitempty"`
}

// BotFullInfo Этот объект содержит полную информацию о самом боте.
type BotFullInfo struct {
	// ID Уникальный идентификатор этого бота. Это число может иметь более 32 значащих бит, и.
	ID int64 `json:"id"`
	// IsBot Всегда True.
	IsBot bool `json:"is_bot"`
	// FirstName Имя бота.
	FirstName string `json:"first_name"`
	// Username Имя пользователя бота.
	Username string `json:"username,omitempty"`
	// ActiveUsernames Если не пуст, список всех активных имён пользователей бота.
	ActiveUsernames []string `json:"active_usernames,omitempty"`
	// CanJoinGroups True , если бота можно добавлять в группы.
	CanJoinGroups bool `json:"can_join_groups"`
	// CanReadAllGroupMessages True , если для бота отключён режим приватности.
	CanReadAllGroupMessages bool `json:"can_read_all_group_messages"`
	// SupportsGuestQueries Истина, если бот поддерживает гостевые запросы из чатов, участником которых он не является.
	SupportsGuestQueries bool `json:"supports_guest_queries"`
	// SupportsInlineQueries Истина, если бот поддерживает встроенные запросы.
	SupportsInlineQueries bool `json:"supports_inline_queries"`
	// InlineQueryPlaceholder Заполнитель для встроенных запросов, который показывается в поле ввода после имени пользователя бота; опускается, если используется заполнитель по умолчанию.
	InlineQueryPlaceholder string `json:"inline_query_placeholder,omitempty"`
	// NeedsInlineQueryLocation Истина, если бот запрашивает геопозицию пользователя с каждым встроенным запросом.
	NeedsInlineQueryLocation bool `json:"needs_inline_query_location"`
	// CanConnectToBusiness True , если бота можно подключить к аккаунту пользователя для управления им.
	CanConnectToBusiness bool `json:"can_connect_to_business"`
	// HasMainWebApp Истина, если у бота есть основное Web App.
	HasMainWebApp bool `json:"has_main_web_app"`
	// HasTopicsEnabled Истина, если у бота включён режим тем форума в личных чатах.
	HasTopicsEnabled bool `json:"has_topics_enabled"`
	// AllowsUsersToCreateTopics True , если бот позволяет пользователям создавать и удалять темы в личных чатах.
	AllowsUsersToCreateTopics bool `json:"allows_users_to_create_topics"`
	// HasTopicSidebar Истина, если темы в личных чатах с ботом отображаются в боковой панели.
	HasTopicSidebar bool `json:"has_topic_sidebar"`
	// CanManageBots True , если можно создавать других ботов для управления этим ботом.
	CanManageBots bool `json:"can_manage_bots"`
	// SupportsJoinRequestQueries Истина, если бот поддерживает запросы на вступление и ему может быть поручена их обработка.
	SupportsJoinRequestQueries bool `json:"supports_join_request_queries"`
}

// Community Представляет сообщество (группу чатов).
type Community struct {
	// ID Уникальный идентификатор этого сообщества. Это число может иметь более 32 значащих бит.
	ID int64 `json:"id"`
	// Name Имя сообщества.
	Name string `json:"name"`
}

// CommunityChatAdded Описывает служебное сообщение о добавлении чата или бота в сообщество.
type CommunityChatAdded struct {
	// Community Новое сообщество, к которому принадлежит чат или бот.
	Community Community `json:"community"`
}

// CommunityChatJoined Описывает служебное сообщение о вступлении пользователя в чат из сообщества.
type CommunityChatJoined struct {
	// Community Сообщество, из которого был выполнен вход в чат.
	Community Community `json:"community"`
}

// CommunityChatRemoved Описывает служебное сообщение об удалении чата или бота из сообщества. В настоящее время не содержит информации.
type CommunityChatRemoved struct{}

// DirectMessagePriceChanged Описывает служебное сообщение об изменении цены прямых сообщений, отправляемых в чат канала.
type DirectMessagePriceChanged struct {
	// AreDirectMessagesEnabled True , если для чата канала включены прямые сообщения; False в противном случае.
	AreDirectMessagesEnabled bool `json:"are_direct_messages_enabled"`
	// DirectMessageStarCount Новое число Telegram Stars, которое пользователи должны платить за каждое прямое сообщение.
	DirectMessageStarCount int64 `json:"direct_message_star_count,omitempty"`
}

// EmojiTypeCustomEmoji Пользовательское эмодзи.
type EmojiTypeCustomEmoji struct {
	// Type Тип эмодзи, всегда “custom_emoji”.
	Type string `json:"type"`
	// CustomEmojiID Идентификатор пользовательского эмодзи. Используйте getCustomEmojiStickers, чтобы получить полную информацию о стикере.
	CustomEmojiID string `json:"custom_emoji_id"`
}

// EmojiTypeEmoji Обычное эмодзи.
type EmojiTypeEmoji struct {
	// Type Тип эмодзи, всегда “emoji”.
	Type string `json:"type"`
	// Emoji Эмодзи.
	Emoji string `json:"emoji"`
}

// InputFile Этот объект представляет содержимое файла для загрузки. Должно отправляться с использованием multipart/form-data обычным способом загрузки файлов через браузер.
type InputFile struct{}

// InputPollMedia Этот объект представляет содержимое описания опроса или объяснения викторины для отправки. Это должно быть одно из следующего:.
type InputPollMedia struct{}

// InputPollOption Этот объект содержит информацию об одном варианте ответа в опросе для отправки.
type InputPollOption struct {
	// Text Текст варианта, 1-100 символов.
	Text string `json:"text"`
	// TextParseMode Режим разбора сущностей в тексте. Подробнее см. параметры форматирования. В настоящее время разрешены только сущности пользовательских эмодзи.
	TextParseMode string `json:"text_parse_mode,omitempty"`
	// TextEntities Сериализованный в JSON список специальных сущностей, встречающихся в тексте варианта опроса. Можно указать вместо text_parse_mode .
	TextEntities []MessageEntity `json:"text_entities,omitempty"`
	// Media Медиа, добавленное в вариант опроса.
	Media *InputPollOptionMedia `json:"media,omitempty"`
}

// InputPollOptionMedia Этот объект представляет содержимое варианта опроса для отправки. Это должно быть одно из следующего:.
type InputPollOptionMedia struct{}

// PaidMessagePriceChanged Описывает служебное сообщение об изменении цены платных сообщений внутри чата.
type PaidMessagePriceChanged struct {
	// PaidMessageStarCount Новое число Telegram Stars, которое пользователи супергруппы, не являющиеся администраторами, должны платить за каждое отправленное сообщение.
	PaidMessageStarCount int64 `json:"paid_message_star_count"`
}

// PaidMessagesWaived Описывает служебное сообщение об использовании отправителем ссылки другого.
type PaidMessagesWaived struct{}

// PollAnswer Этот объект представляет ответ пользователя в неанонимном опросе.
type PollAnswer struct {
	// PollID Уникальный идентификатор опроса.
	PollID string `json:"poll_id"`
	// VoterChat Чат, изменивший ответ в опросе, если голосующий анонимен.
	VoterChat *Chat `json:"voter_chat,omitempty"`
	// User Пользователь, изменивший ответ на опрос, если голосующий не анонимен.
	User *User `json:"user,omitempty"`
	// OptionIDs Идентификаторы выбранных вариантов ответа с нумерацией от 0. Может быть пустым, если голос был отозван.
	OptionIDs []int64 `json:"option_ids"`
	// OptionPersistentIDs Постоянные идентификаторы выбранных вариантов ответа. Может быть пустым, если голос был отозван.
	OptionPersistentIDs []string `json:"option_persistent_ids"`
}

// PollOptionAdded Описывает служебное сообщение о варианте, добавленном в опрос.
type PollOptionAdded struct {
	// PollMessage Сообщение с опросом, в который был добавлен вариант, если известно. Обратите внимание:.
	PollMessage MaybeInaccessibleMessage `json:"poll_message,omitempty"`
	// OptionPersistentID Уникальный идентификатор добавленного варианта.
	OptionPersistentID string `json:"option_persistent_id"`
	// OptionText Текст варианта.
	OptionText string `json:"option_text"`
	// OptionTextEntities Специальные сущности, которые встречаются в option_text.
	OptionTextEntities []MessageEntity `json:"option_text_entities,omitempty"`
}

// UnmarshalJSON Десериализация объекта PollOptionAdded с union-полями.
//
//goland:noinspection DuplicatedCode,GoErrorStringFormat
func (o *PollOptionAdded) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "PollOptionAdded: не удалось разобрать union-поле %s: %v."

	type pollOptionAddedAlias PollOptionAdded

	var (
		aux = struct {
			PollMessage json.RawMessage `json:"poll_message"`
			*pollOptionAddedAlias
		}{pollOptionAddedAlias: (*pollOptionAddedAlias)(o)}
	)

	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.PollMessage) > 0 {
		if o.PollMessage, err = unmarshalMaybeInaccessibleMessage(aux.PollMessage); err != nil {
			err = fmt.Errorf(errTemplate, "poll_message", err)
			return
		}
	}

	return
}

// PollOptionDeleted Описывает служебное сообщение об удалённом варианте опроса.
type PollOptionDeleted struct {
	// PollMessage Сообщение с опросом, из которого был удалён вариант, если известно. Обратите внимание:.
	PollMessage MaybeInaccessibleMessage `json:"poll_message,omitempty"`
	// OptionPersistentID Уникальный идентификатор удалённого варианта.
	OptionPersistentID string `json:"option_persistent_id"`
	// OptionText Текст варианта.
	OptionText string `json:"option_text"`
	// OptionTextEntities Специальные сущности, которые встречаются в option_text.
	OptionTextEntities []MessageEntity `json:"option_text_entities,omitempty"`
}

// UnmarshalJSON Десериализация объекта PollOptionDeleted с union-полями.
//
//goland:noinspection DuplicatedCode,GoErrorStringFormat
func (o *PollOptionDeleted) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "PollOptionDeleted: не удалось разобрать union-поле %s: %v."

	type pollOptionDeletedAlias PollOptionDeleted

	var (
		aux = struct {
			PollMessage json.RawMessage `json:"poll_message"`
			*pollOptionDeletedAlias
		}{pollOptionDeletedAlias: (*pollOptionDeletedAlias)(o)}
	)

	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.PollMessage) > 0 {
		if o.PollMessage, err = unmarshalMaybeInaccessibleMessage(aux.PollMessage); err != nil {
			err = fmt.Errorf(errTemplate, "poll_message", err)
			return
		}
	}

	return
}

// PreparedKeyboardButton Описывает кнопку клавиатуры для использования пользователем мини-приложения.
type PreparedKeyboardButton struct {
	// ID Уникальный идентификатор кнопки клавиатуры.
	ID string `json:"id"`
}

// ResponseParameters Описывает причину неуспешного запроса.
type ResponseParameters struct {
	// MigrateToChatID Группа была перенесена в супергруппу с указанным идентификатором. Это число может.
	MigrateToChatID int64 `json:"migrate_to_chat_id,omitempty"`
	// RetryAfter В случае превышения лимита частоты запросов — число секунд, оставшихся до повторения запроса.
	RetryAfter int64 `json:"retry_after,omitempty"`
}

// SentGuestMessage Описывает встроенное сообщение, отправленное гостевым ботом.
type SentGuestMessage struct {
	// InlineMessageID Идентификатор отправленного встроенного сообщения.
	InlineMessageID string `json:"inline_message_id"`
}

// StarAmount Описывает количество Telegram Stars.
type StarAmount struct {
	// Amount Целочисленное количество Telegram Stars, округлённое до 0; может быть отрицательным.
	Amount int64 `json:"amount"`
	// NanostarAmount Число долей 1/1000000000 от Telegram Stars; от -999999999 до 999999999; может быть отрицательным только если сумма неположительная.
	NanostarAmount int64 `json:"nanostar_amount,omitempty"`
}

// TonWalletTransfer Описывает служебное сообщение о переводе с кошелька TON.
type TonWalletTransfer struct {
	// TransactionID Уникальный идентификатор транзакции; может быть пустым, если перевод ещё не был отправлен.
	TransactionID string `json:"transaction_id"`
	// PeerAddress Адрес получателя перевода в блокчейне TON.
	PeerAddress string `json:"peer_address"`
	// Amount Сумма переданной криптовалюты в наименьших единицах криптовалюты в виде десятичного числа; отрицательное значение для исходящих переводов.
	Amount string `json:"amount"`
	// Comment Комментарий к переводу; опускается, если комментарий зашифрован.
	Comment string `json:"comment,omitempty"`
}

// WebAppData Описывает данные, отправленные боту из Web App.
type WebAppData struct {
	// Data Данные. Учтите, что плохой клиент может отправлять произвольные данные в этом поле.
	Data string `json:"data"`
	// ButtonText Текст кнопки клавиатуры web_app, с которой было открыто Web App. Учтите, что недобросовестный клиент может отправить произвольные данные в это поле.
	ButtonText string `json:"button_text"`
}
