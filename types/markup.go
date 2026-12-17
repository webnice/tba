package types

// WebAppInfo Описывает веб-приложение.
type WebAppInfo struct {
	// URL HTTPS URL веб-приложения для открытия с дополнительными данными, как указано в Initializing Web Apps.
	URL string `json:"url"`
}

// ReplyKeyboardMarkup Этот объект представляет настраиваемую клавиатуру с вариантами ответа.
type ReplyKeyboardMarkup struct {
	// Keyboard Массив рядов кнопок, каждый из которых представлен массивом объектов KeyboardButton.
	Keyboard [][]KeyboardButton `json:"keyboard"`
	// IsPersistent Запрашивает у клиентов всегда показывать клавиатуру, когда обычная клавиатура скрыта.
	IsPersistent bool `json:"is_persistent,omitempty"`
	// ResizeKeyboard Запрашивает у клиентов изменять размер клавиатуры по вертикали для оптимальной подгонки.
	ResizeKeyboard bool `json:"resize_keyboard,omitempty"`
	// OneTimeKeyboard Запрашивает у клиентов скрывать клавиатуру, как только она была использована.
	OneTimeKeyboard bool `json:"one_time_keyboard,omitempty"`
	// InputFieldPlaceholder Текст-подсказка для поля ввода, когда клавиатура активна; 1-64 символа.
	InputFieldPlaceholder string `json:"input_field_placeholder,omitempty"`
	// Selective Используйте этот параметр, если нужно показать клавиатуру только определённым пользователям.
	Selective bool `json:"selective,omitempty"`
	// ForceReply Передайте Истина, если пользователю должен показываться интерфейс ответа.
	ForceReply bool `json:"force_reply,omitempty"`
}

// KeyboardButton Этот объект представляет одну кнопку клавиатуры ответа.
type KeyboardButton struct {
	// Text Текст кнопки. Если не используются поля, кроме text, icon_custom_emoji_id и style, текст будет отправлен как сообщение при нажатии кнопки.
	Text string `json:"text"`
	// IconCustomEmojiID Уникальный идентификатор пользовательского эмодзи, отображаемого перед текстом кнопки.
	IconCustomEmojiID string `json:"icon_custom_emoji_id,omitempty"`
	// Style Стиль кнопки. Должен быть одним из “danger” (красный), “success” (зелёный) или “primary” (синий).
	Style string `json:"style,omitempty"`
	// RequestUsers Если указано, нажатие кнопки откроет список подходящих пользователей.
	RequestUsers *KeyboardButtonRequestUsers `json:"request_users,omitempty"`
	// RequestChat Если указано, нажатие кнопки откроет список подходящих чатов.
	RequestChat *KeyboardButtonRequestChat `json:"request_chat,omitempty"`
	// RequestManagedBot Если указано, нажатие кнопки предложит пользователю создать и передать бота, которым будет управлять текущий бот.
	RequestManagedBot *KeyboardButtonRequestManagedBot `json:"request_managed_bot,omitempty"`
	// RequestContact Если True, номер телефона пользователя будет отправлен как контакт при нажатии кнопки.
	RequestContact bool `json:"request_contact,omitempty"`
	// RequestLocation Если True, текущая геопозиция пользователя будет отправлена при нажатии кнопки.
	RequestLocation bool `json:"request_location,omitempty"`
	// RequestPoll Если указано, пользователю будет предложено создать опрос и отправить его боту при нажатии кнопки.
	RequestPoll *KeyboardButtonPollType `json:"request_poll,omitempty"`
	// WebApp Если указано, описанное Web App будет запущено при нажатии кнопки.
	WebApp *WebAppInfo `json:"web_app,omitempty"`
}

// KeyboardButtonRequestUsers Этот объект определяет критерии для запроса подходящих пользователей.
type KeyboardButtonRequestUsers struct {
	// RequestID Подписанный 32-битный идентификатор запроса, который будет получен обратно в объекте UsersShared.
	RequestID int64 `json:"request_id"`
	// UserIsBot Передайте Истина, чтобы запросить ботов, передайте Ложь, чтобы запросить обычных пользователей.
	UserIsBot bool `json:"user_is_bot,omitempty"`
	// UserIsPremium Передайте Истина, чтобы запросить пользователей Telegram Premium, передайте Ложь, чтобы запросить пользователей без Premium.
	UserIsPremium bool `json:"user_is_premium,omitempty"`
	// MaxQuantity Максимальное число выбираемых пользователей; 1-10. По умолчанию 1.
	MaxQuantity int64 `json:"max_quantity,omitempty"`
	// RequestName Передайте Истина, чтобы запросить имена и фамилии пользователей.
	RequestName bool `json:"request_name,omitempty"`
	// RequestUsername Передайте Истина, чтобы запросить имена пользователей.
	RequestUsername bool `json:"request_username,omitempty"`
	// RequestPhoto Передайте Истина, чтобы запросить фото пользователей.
	RequestPhoto bool `json:"request_photo,omitempty"`
}

// KeyboardButtonRequestChat Этот объект определяет критерии для запроса подходящего чата.
type KeyboardButtonRequestChat struct {
	// RequestID Подписанный 32-битный идентификатор запроса, который будет получен обратно в объекте ChatShared.
	RequestID int64 `json:"request_id"`
	// ChatIsChannel Передайте Истина, чтобы запросить чат канала, передайте Ложь, чтобы запросить чат группы или супергруппы.
	ChatIsChannel bool `json:"chat_is_channel"`
	// ChatIsForum Передайте Истина, чтобы запросить супергруппу с форумом, передайте Ложь, чтобы запросить чат без форума.
	ChatIsForum bool `json:"chat_is_forum,omitempty"`
	// ChatHasUsername Передайте Истина, чтобы запросить супергруппу или канал с именем пользователя, передайте Ложь, чтобы запросить чат без имени пользователя.
	ChatHasUsername bool `json:"chat_has_username,omitempty"`
	// ChatIsCreated Передайте Истина, чтобы запросить чат, принадлежащий пользователю.
	ChatIsCreated bool `json:"chat_is_created,omitempty"`
	// UserAdministratorRights Сериализованный в JSON объект с перечнем требуемых прав администратора пользователя в чате.
	UserAdministratorRights *ChatAdministratorRights `json:"user_administrator_rights,omitempty"`
	// BotAdministratorRights Сериализованный в JSON объект с перечнем требуемых прав администратора бота в чате.
	BotAdministratorRights *ChatAdministratorRights `json:"bot_administrator_rights,omitempty"`
	// BotIsMember Передайте Истина, чтобы запросить чат с ботом в качестве участника.
	BotIsMember bool `json:"bot_is_member,omitempty"`
	// RequestTitle Передайте Истина, чтобы запросить название чата.
	RequestTitle bool `json:"request_title,omitempty"`
	// RequestUsername Передайте Истина, чтобы запросить имя пользователя чата.
	RequestUsername bool `json:"request_username,omitempty"`
	// RequestPhoto Передайте Истина, чтобы запросить фото чата.
	RequestPhoto bool `json:"request_photo,omitempty"`
}

// KeyboardButtonRequestManagedBot Этот объект определяет параметры создания управляемого бота.
type KeyboardButtonRequestManagedBot struct {
	// RequestID Подписанный 32-битный идентификатор запроса. Должен быть уникальным в пределах сообщения.
	RequestID int64 `json:"request_id"`
	// SuggestedName Предлагаемое название бота.
	SuggestedName string `json:"suggested_name,omitempty"`
	// SuggestedUsername Предлагаемое имя пользователя для бота. Имя пользователя должно заканчиваться на “bot”.
	SuggestedUsername string `json:"suggested_username,omitempty"`
}

// KeyboardButtonPollType Этот объект представляет тип опроса, который разрешено создавать и отправлять при нажатии соответствующей кнопки.
type KeyboardButtonPollType struct {
	// Type Если передан quiz, пользователю будет разрешено создавать только опросы в режиме викторины.
	Type string `json:"type,omitempty"`
}

// ReplyKeyboardRemove При получении сообщения с этим объектом клиенты Telegram удалят текущую пользовательскую клавиатуру.
type ReplyKeyboardRemove struct {
	// RemoveKeyboard Запрашивает у клиентов удалить пользовательскую клавиатуру.
	RemoveKeyboard bool `json:"remove_keyboard"`
	// Selective Используйте этот параметр, если нужно убрать клавиатуру только для определённых пользователей.
	Selective bool `json:"selective,omitempty"`
}

// InlineKeyboardMarkup Этот объект представляет встроенную клавиатуру, отображаемую рядом с сообщением, к которому она относится.
type InlineKeyboardMarkup struct {
	// InlineKeyboard Массив рядов кнопок, каждый из которых представлен массивом объектов InlineKeyboardButton.
	InlineKeyboard [][]InlineKeyboardButton `json:"inline_keyboard"`
	// ForceReply Передайте Истина, если пользователю должен показываться интерфейс ответа.
	ForceReply bool `json:"force_reply,omitempty"`
}

// InlineKeyboardButton Этот объект представляет одну кнопку встроенной клавиатуры.
type InlineKeyboardButton struct {
	// Text Текст метки на кнопке.
	Text string `json:"text"`
	// IconCustomEmojiID Уникальный идентификатор пользовательского эмодзи, отображаемого перед текстом кнопки.
	IconCustomEmojiID string `json:"icon_custom_emoji_id,omitempty"`
	// Style Стиль кнопки. Должен быть одним из “danger” (красный), “success” (зелёный) или “primary” (синий).
	Style string `json:"style,omitempty"`
	// URL HTTP или tg:// URL, который откроется при нажатии на кнопку.
	URL string `json:"url,omitempty"`
	// CallbackData Данные для отправки боту в запросе обратного вызова при нажатии кнопки, 1–64 байта.
	CallbackData string `json:"callback_data,omitempty"`
	// WebApp Описание Web App, которое будет запущено при нажатии пользователем кнопки.
	WebApp *WebAppInfo `json:"web_app,omitempty"`
	// LoginURL HTTPS URL для автоматической авторизации пользователя. Можно использовать вместо Telegram Login Widget.
	LoginURL *LoginURL `json:"login_url,omitempty"`
	// SwitchInlineQuery Если задано, нажатие кнопки предложит пользователю выбрать один из его чатов и вставить указанный встроенный запрос в поле ввода.
	SwitchInlineQuery string `json:"switch_inline_query,omitempty"`
	// SwitchInlineQueryCurrentChat Если задано, нажатие кнопки вставит имя пользователя бота и указанный встроенный запрос в поле ввода текущего чата.
	SwitchInlineQueryCurrentChat string `json:"switch_inline_query_current_chat,omitempty"`
	// SwitchInlineQueryChosenChat Если задано, нажатие кнопки предложит пользователю выбрать один из его чатов указанного типа.
	SwitchInlineQueryChosenChat *SwitchInlineQueryChosenChat `json:"switch_inline_query_chosen_chat,omitempty"`
	// CopyText Описание кнопки, копирующей указанный текст в буфер обмена.
	CopyText *CopyTextButton `json:"copy_text,omitempty"`
	// CallbackGame Описание игры, которая будет запущена при нажатии пользователем кнопки.
	CallbackGame *CallbackGame `json:"callback_game,omitempty"`
	// Pay Укажите True, чтобы отправить кнопку Pay.
	Pay bool `json:"pay,omitempty"`
	// Disabled Если задано, кнопка отключена и ничего не делает.
	Disabled *DisabledButton `json:"disabled,omitempty"`
}

// LoginURL Этот объект представляет параметр кнопки встроенной клавиатуры, используемой для автоматической авторизации пользователя.
type LoginURL struct {
	// URL HTTPS URL для открытия с добавлением данных авторизации пользователя в строку запроса при нажатии кнопки.
	URL string `json:"url"`
	// ForwardText Новый текст кнопки в пересланных сообщениях.
	ForwardText string `json:"forward_text,omitempty"`
	// BotUsername Юзернейм бота, который будет использоваться для авторизации пользователя.
	BotUsername string `json:"bot_username,omitempty"`
	// RequestWriteAccess Передайте Истина, чтобы запросить разрешение для вашего бота отправлять сообщения пользователю.
	RequestWriteAccess bool `json:"request_write_access,omitempty"`
}

// SwitchInlineQueryChosenChat Этот объект представляет встроенную кнопку, переключающую текущего пользователя во встроенный режим в выбранном чате.
type SwitchInlineQueryChosenChat struct {
	// Query Встроенный запрос по умолчанию, вставляемый в поле ввода.
	Query string `json:"query,omitempty"`
	// AllowUserChats True, если можно выбирать личные чаты с пользователями.
	AllowUserChats bool `json:"allow_user_chats,omitempty"`
	// AllowBotChats True, если можно выбирать личные чаты с ботами.
	AllowBotChats bool `json:"allow_bot_chats,omitempty"`
	// AllowGroupChats True, если можно выбирать групповые чаты и супергруппы.
	AllowGroupChats bool `json:"allow_group_chats,omitempty"`
	// AllowChannelChats True, если можно выбирать чаты каналов.
	AllowChannelChats bool `json:"allow_channel_chats,omitempty"`
}

// CopyTextButton Этот объект представляет кнопку встроенной клавиатуры, копирующую указанный текст в буфер обмена.
type CopyTextButton struct {
	// Text Текст для копирования в буфер обмена; 1-256 символов.
	Text string `json:"text"`
}

// ForceReply При получении сообщения с этим объектом клиенты Telegram отобразят пользователю интерфейс ответа.
type ForceReply struct {
	// ForceReply Показывает интерфейс ответа пользователю, как будто он вручную выбрал сообщение бота и нажал 'Reply'.
	ForceReply bool `json:"force_reply"`
	// InputFieldPlaceholder Текст-подсказка для поля ввода, когда активен ответ; 1-64 символа.
	InputFieldPlaceholder string `json:"input_field_placeholder,omitempty"`
	// Selective Используйте этот параметр, если нужно принудительно запросить ответ только от определённых пользователей.
	Selective bool `json:"selective,omitempty"`
}

// MenuButtonCommands Представляет кнопку меню, которая открывает список команд бота.
type MenuButtonCommands struct {
	// Type Тип кнопки, должно быть commands.
	Type string `json:"type"`
}

// MenuButtonWebApp Представляет кнопку меню, которая запускает Web App.
type MenuButtonWebApp struct {
	// Type Тип кнопки, должно быть web_app.
	Type string `json:"type"`
	// Text Текст на кнопке.
	Text string `json:"text"`
	// WebApp Описание Web App, которое будет запущено при нажатии пользователем кнопки.
	WebApp WebAppInfo `json:"web_app"`
}

// MenuButtonDefault Описывает, что конкретное значение для кнопки меню не было установлено.
type MenuButtonDefault struct {
	// Type Тип кнопки, должно быть default.
	Type string `json:"type"`
}

// SentWebAppMessage Описывает встроенное сообщение, отправленное Web App от имени пользователя.
type SentWebAppMessage struct {
	// InlineMessageID Идентификатор отправленного встроенного сообщения.
	InlineMessageID string `json:"inline_message_id,omitempty"`
}

// CallbackGame Заполнитель, в настоящее время не содержащий информации.
type CallbackGame struct{}

// DisabledButton Этот объект представляет отключённую кнопку, которая ничего не делает.
type DisabledButton struct{}
