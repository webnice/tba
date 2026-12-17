package types

// Update Этот объект представляет входящее обновление. В любом обновлении может присутствовать не более одного необязательного поля.
type Update struct {
	// UpdateID Уникальный идентификатор обновления. Идентификаторы обновлений начинаются с некоторого положительного числа и последовательно увеличиваются.
	UpdateID int64 `json:"update_id"`
	// Message Новое входящее сообщение любого вида — текст, фото, стикер и т. д.
	Message *Message `json:"message,omitempty"`
	// EditedMessage Новая версия сообщения, известного боту, которое было отредактировано.
	EditedMessage *Message `json:"edited_message,omitempty"`
	// ChannelPost Новая входящая публикация канала любого вида — текст, фото, стикер и т. д.
	ChannelPost *Message `json:"channel_post,omitempty"`
	// EditedChannelPost Новая версия публикации канала, известной боту, которая была отредактирована.
	EditedChannelPost *Message `json:"edited_channel_post,omitempty"`
	// BusinessConnection Бот был подключён к бизнес-аккаунту или отключён от него, либо пользователь изменил существующее подключение к боту.
	BusinessConnection *BusinessConnection `json:"business_connection,omitempty"`
	// BusinessMessage Новое сообщение из подключённого бизнес-аккаунта.
	BusinessMessage *Message `json:"business_message,omitempty"`
	// EditedBusinessMessage Новая версия сообщения из подключённого бизнес-аккаунта.
	EditedBusinessMessage *Message `json:"edited_business_message,omitempty"`
	// DeletedBusinessMessages Сообщения были удалены из подключённого бизнес-аккаунта.
	DeletedBusinessMessages *BusinessMessagesDeleted `json:"deleted_business_messages,omitempty"`
	// GuestMessage Новое гостевое сообщение. Бот может использовать поле Message.guest_query_id и метод answerGuestQuery, чтобы отправить сообщение в ответ.
	GuestMessage *Message `json:"guest_message,omitempty"`
	// MessageReaction Пользователь изменил реакцию на сообщение.
	MessageReaction *MessageReactionUpdated `json:"message_reaction,omitempty"`
	// MessageReactionCount Реакции на сообщение с анонимными реакциями были изменены.
	MessageReactionCount *MessageReactionCountUpdated `json:"message_reaction_count,omitempty"`
	// InlineQuery Новый входящий встроенный запрос.
	InlineQuery *InlineQuery `json:"inline_query,omitempty"`
	// ChosenInlineResult Результат встроенного запроса, выбранный пользователем и отправленный собеседнику.
	ChosenInlineResult *ChosenInlineResult `json:"chosen_inline_result,omitempty"`
	// CallbackQuery Новый входящий запрос обратного вызова.
	CallbackQuery *CallbackQuery `json:"callback_query,omitempty"`
	// WidgetQuery Новый входящий запрос от виджета в сообщении, отправленном ботом или через бота.
	WidgetQuery *WidgetQuery `json:"widget_query,omitempty"`
	// SharedWidgetQuery Новый входящий запрос от пересланного сообщения с общим виджетом.
	SharedWidgetQuery *SharedWidgetQuery `json:"shared_widget_query,omitempty"`
	// ShippingQuery Новый входящий запрос на доставку. Только для счетов с гибкой ценой.
	ShippingQuery *ShippingQuery `json:"shipping_query,omitempty"`
	// PreCheckoutQuery Новый входящий запрос предоплаты. Содержит полную информацию об оформлении заказа.
	PreCheckoutQuery *PreCheckoutQuery `json:"pre_checkout_query,omitempty"`
	// PurchasedPaidMedia Пользователь купил платное медиа с непустой полезной нагрузкой, отправленной ботом в чате, не являющемся каналом.
	PurchasedPaidMedia *PaidMediaPurchased `json:"purchased_paid_media,omitempty"`
	// Poll Новое состояние опроса. Боты получают только обновления о вручную остановленных опросах и опросах, отправленных ботом.
	Poll *Poll `json:"poll,omitempty"`
	// PollAnswer Пользователь изменил свой ответ в неанонимном опросе. Боты получают новые голоса только в опросах, отправленных самим ботом.
	PollAnswer *PollAnswer `json:"poll_answer,omitempty"`
	// MyChatMember Статус участника чата у бота был обновлён в чате.
	MyChatMember *ChatMemberUpdated `json:"my_chat_member,omitempty"`
	// ChatMember Статус участника чата был обновлён в чате.
	ChatMember *ChatMemberUpdated `json:"chat_member,omitempty"`
	// ChatJoinRequest Отправлен запрос на вступление в чат. Чтобы получать эти обновления, бот должен иметь право администратора can_invite_users в чате.
	ChatJoinRequest *ChatJoinRequest `json:"chat_join_request,omitempty"`
	// ChatBoost Буст чата был добавлен или изменён. Чтобы получать эти обновления, бот должен быть администратором в чате.
	ChatBoost *ChatBoostUpdated `json:"chat_boost,omitempty"`
	// RemovedChatBoost Буст был удалён из чата. Чтобы получать эти обновления, бот должен быть администратором в чате.
	RemovedChatBoost *ChatBoostRemoved `json:"removed_chat_boost,omitempty"`
	// ManagedBot Создан новый бот для управления текущим ботом, либо изменены токен или владелец управляемого бота.
	ManagedBot *ManagedBotUpdated `json:"managed_bot,omitempty"`
	// Subscription Подписка пользователя на платежи изменилась.
	Subscription *BotSubscriptionUpdated `json:"subscription,omitempty"`
	// StoppedMessageGeneration Пользователь попросил бота остановить генерацию сообщения.
	StoppedMessageGeneration *MessageGenerationStopped `json:"stopped_message_generation,omitempty"`
}

// WebhookInfo Описывает текущий статус вебхука.
type WebhookInfo struct {
	// URL URI вебхука; может быть пустым, если вебхук не настроен.
	URL string `json:"url"`
	// HasCustomCertificate True, если для проверки сертификата вебхука предоставлен пользовательский сертификат.
	HasCustomCertificate bool `json:"has_custom_certificate"`
	// PendingUpdateCount Количество обновлений, ожидающих доставки.
	PendingUpdateCount int64 `json:"pending_update_count"`
	// IPAddress Текущий используемый IP-адрес вебхука.
	IPAddress string `json:"ip_address,omitempty"`
	// LastErrorDate Время Unix последней ошибки при попытке доставить обновление через вебхук.
	LastErrorDate int64 `json:"last_error_date,omitempty"`
	// LastErrorMessage Сообщение об ошибке в читаемом формате для самой недавней ошибки, произошедшей при попытке доставки обновления через вебхук.
	LastErrorMessage string `json:"last_error_message,omitempty"`
	// LastSynchronizationErrorDate Время Unix последней ошибки при попытке синхронизации доступных обновлений с дата-центрами Telegram.
	LastSynchronizationErrorDate int64 `json:"last_synchronization_error_date,omitempty"`
	// MaxConnections Максимально допустимое число одновременных HTTPS-подключений к вебхуку для доставки обновлений.
	MaxConnections int64 `json:"max_connections,omitempty"`
	// AllowedUpdates Список типов обновлений, на которые подписан бот. По умолчанию все типы обновлений, кроме chat_member, message_reaction и message_reaction_count.
	AllowedUpdates []string `json:"allowed_updates,omitempty"`
}
