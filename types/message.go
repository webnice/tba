package types

import (
	"encoding/json"
	"fmt"
)

// Message Этот объект представляет сообщение.
type Message struct {
	// MessageID Уникальный идентификатор сообщения внутри этого чата; 0 для эфемерных сообщений. В отдельных случаях (например, сообщение с видео, отправленное в.
	MessageID int64 `json:"message_id"`
	// MessageThreadID Уникальный идентификатор треда сообщений или темы форума, к которой принадлежит сообщение; только для супергрупп и личных чатов.
	MessageThreadID int64 `json:"message_thread_id,omitempty"`
	// DirectMessagesTopic Информация о теме чата прямых сообщений, содержащей сообщение.
	DirectMessagesTopic *DirectMessagesTopic `json:"direct_messages_topic,omitempty"`
	// From Отправитель сообщения; может быть пустым для сообщений, отправленных в каналы. Для обратной совместимости, если сообщение было отправлено от имени чата.
	From *User `json:"from,omitempty"`
	// SenderChat Отправитель сообщения, когда оно отправлено от имени чата. Например, сама супергруппа для сообщений, отправленных её анонимными администраторами,.
	SenderChat *Chat `json:"sender_chat,omitempty"`
	// SenderBoostCount Если отправитель сообщения сделал буст чата, число бустов, добавленных пользователем.
	SenderBoostCount int64 `json:"sender_boost_count,omitempty"`
	// SenderBusinessBot Бот, который фактически отправил сообщение от имени бизнес-аккаунта. Доступно только для исходящих сообщений, отправленных от имени.
	SenderBusinessBot *User `json:"sender_business_bot,omitempty"`
	// SenderTag Тег или пользовательский заголовок отправителя сообщения; только для супергрупп.
	SenderTag string `json:"sender_tag,omitempty"`
	// ReceiverUser Для эфемерных сообщений — пользователь, получивший сообщение.
	ReceiverUser *User `json:"receiver_user,omitempty"`
	// EphemeralMessageID Для эфемерных сообщений — идентификатор эфемерного сообщения внутри этого чата. Идентификатор может быть повторно использован для другого.
	EphemeralMessageID int64 `json:"ephemeral_message_id,omitempty"`
	// Date Дата отправки сообщения в формате Unix-времени. Всегда положительное число, представляющее допустимую дату.
	Date Time `json:"date"`
	// GuestQueryID Уникальный идентификатор гостевого запроса. Используйте этот идентификатор с методом answerGuestQuery, чтобы отправить ответное сообщение. Если.
	GuestQueryID string `json:"guest_query_id,omitempty"`
	// BusinessConnectionID Уникальный идентификатор бизнес-подключения, от которого было получено сообщение. Если не пусто, сообщение принадлежит чату.
	BusinessConnectionID string `json:"business_connection_id,omitempty"`
	// Chat Чат, которому принадлежит сообщение.
	Chat Chat `json:"chat"`
	// ForwardOrigin Информация об исходном сообщении для пересланных сообщений.
	ForwardOrigin MessageOrigin `json:"forward_origin,omitempty"`
	// IsTopicMessage Истина, если сообщение отправлено в тему форумной супергруппы или личного чата с ботом.
	IsTopicMessage bool `json:"is_topic_message,omitempty"`
	// IsAutomaticForward Истина, если сообщение является публикацией канала, автоматически пересланной в связанную группу обсуждения.
	IsAutomaticForward bool `json:"is_automatic_forward,omitempty"`
	// ReplyToMessage Для ответов в том же чате и ветке сообщений — исходное сообщение. Обратите внимание: объект Message в этом поле не будет содержать дальнейших.
	ReplyToMessage *Message `json:"reply_to_message,omitempty"`
	// ExternalReply Информация о сообщении, на которое даётся ответ, которое может исходить из другого чата или темы форума.
	ExternalReply *ExternalReplyInfo `json:"external_reply,omitempty"`
	// Quote Для ответов с цитированием части исходного сообщения — процитированная часть сообщения.
	Quote *TextQuote `json:"quote,omitempty"`
	// ReplyToStory Для ответов на историю — исходная история.
	ReplyToStory *Story `json:"reply_to_story,omitempty"`
	// ReplyToChecklistTaskID Идентификатор конкретной задачи чек-листа, на которую даётся ответ.
	ReplyToChecklistTaskID int64 `json:"reply_to_checklist_task_id,omitempty"`
	// ReplyToPollOptionID Постоянный идентификатор конкретного варианта опроса, на который даётся ответ.
	ReplyToPollOptionID string `json:"reply_to_poll_option_id,omitempty"`
	// ViaBot Бот, через которого было отправлено сообщение.
	ViaBot *User `json:"via_bot,omitempty"`
	// GuestBotCallerUser Для сообщения, отправленного гостевым ботом, это пользователь, исходное сообщение которого вызвало ответ бота.
	GuestBotCallerUser *User `json:"guest_bot_caller_user,omitempty"`
	// GuestBotCallerChat Для сообщения, отправленного гостевым ботом, это чат, исходное сообщение которого вызвало ответ бота.
	GuestBotCallerChat *Chat `json:"guest_bot_caller_chat,omitempty"`
	// EditDate Дата последнего редактирования сообщения в формате Unix-времени.
	EditDate int64 `json:"edit_date,omitempty"`
	// HasProtectedContent Истина, если сообщение нельзя переслать.
	HasProtectedContent bool `json:"has_protected_content,omitempty"`
	// IsFromOffline Истина, если сообщение было отправлено неявным действием, например, как бизнес-сообщение об отсутствии или приветствия, или как.
	IsFromOffline bool `json:"is_from_offline,omitempty"`
	// IsPaidPost Истина, если сообщение является платной публикацией. Обратите внимание, что такие публикации нельзя удалять в течение 24 часов для получения.
	IsPaidPost bool `json:"is_paid_post,omitempty"`
	// MediaGroupID Уникальный идентификатор внутри этого чата медиагруппы сообщений, к которой принадлежит это сообщение.
	MediaGroupID string `json:"media_group_id,omitempty"`
	// AuthorSignature Подпись автора публикации для сообщений в каналах или пользовательский заголовок анонимного администратора группы.
	AuthorSignature string `json:"author_signature,omitempty"`
	// PaidStarCount Число Telegram Stars, уплаченных отправителем сообщения за его отправку.
	PaidStarCount int64 `json:"paid_star_count,omitempty"`
	// Text Для текстовых сообщений — фактический текст сообщения в кодировке UTF-8.
	Text string `json:"text,omitempty"`
	// Entities Для текстовых сообщений — специальные сущности, такие как имена пользователей, URL, команды бота и т. д., встречающиеся в тексте.
	Entities []MessageEntity `json:"entities,omitempty"`
	// LinkPreviewOptions Параметры, используемые для генерации предпросмотра ссылок для сообщения, если это текстовое сообщение и параметры предпросмотра ссылок.
	LinkPreviewOptions *LinkPreviewOptions `json:"link_preview_options,omitempty"`
	// SuggestedPostInfo Информация о параметрах предложенной публикации, если сообщение является предложенной публикацией в чате прямых сообщений канала. Если.
	SuggestedPostInfo *SuggestedPostInfo `json:"suggested_post_info,omitempty"`
	// EffectID Уникальный идентификатор эффекта сообщения, добавленного к сообщению.
	EffectID string `json:"effect_id,omitempty"`
	// RichMessage Сообщение — сообщение с форматированием.
	RichMessage *RichMessage `json:"rich_message,omitempty"`
	// Animation Сообщение — анимация, информация об анимации. Для обратной совместимости, когда это поле установлено, также будет установлено поле document.
	Animation *Animation `json:"animation,omitempty"`
	// Audio Сообщение — аудиофайл, информация о файле.
	Audio *Audio `json:"audio,omitempty"`
	// Document Сообщение — обычный файл, информация о файле.
	Document *Document `json:"document,omitempty"`
	// LivePhoto Сообщение — живое фото, информация о живом фото. Для обратной совместимости, когда это поле установлено, также будет установлено поле photo.
	LivePhoto *LivePhoto `json:"live_photo,omitempty"`
	// PaidMedia Сообщение содержит платное медиа; информация о платном медиа.
	PaidMedia *PaidMediaInfo `json:"paid_media,omitempty"`
	// Photo Сообщение — фото, доступные размеры фото.
	Photo []PhotoSize `json:"photo,omitempty"`
	// Sticker Сообщение — стикер, информация о стикере.
	Sticker *Sticker `json:"sticker,omitempty"`
	// Story Сообщение — пересланная история.
	Story *Story `json:"story,omitempty"`
	// Video Сообщение — видео, информация о видео.
	Video *Video `json:"video,omitempty"`
	// VideoNote Сообщение — видеозаметка, информация о видеосообщении.
	VideoNote *VideoNote `json:"video_note,omitempty"`
	// Voice Сообщение — голосовое сообщение, информация о файле.
	Voice *Voice `json:"voice,omitempty"`
	// Widget Сообщение — HTML-виджет, информация о виджете.
	Widget *Widget `json:"widget,omitempty"`
	// Caption Подпись для анимации, аудио, документа, живого фото, платного медиа, фотографии, видео, голосового сообщения или виджета.
	Caption string `json:"caption,omitempty"`
	// CaptionEntities Для сообщений с подписью — специальные сущности, такие как имена пользователей, URL, команды бота и т. д., встречающиеся в подписи.
	CaptionEntities []MessageEntity `json:"caption_entities,omitempty"`
	// ShowCaptionAboveMedia Истина, если подпись должна отображаться над медиа сообщения или виджетом.
	ShowCaptionAboveMedia bool `json:"show_caption_above_media,omitempty"`
	// HasMediaSpoiler Истина, если медиа сообщения закрыто анимацией спойлера.
	HasMediaSpoiler bool `json:"has_media_spoiler,omitempty"`
	// Checklist Сообщение — чек-лист.
	Checklist *Checklist `json:"checklist,omitempty"`
	// Contact Сообщение — общий контакт, информация о контакте.
	Contact *Contact `json:"contact,omitempty"`
	// Dice Сообщение — игральная кость со случайным значением.
	Dice *Dice `json:"dice,omitempty"`
	// Game Сообщение — игра, информация об игре. Подробнее об играх ».
	Game *Game `json:"game,omitempty"`
	// Poll Сообщение — нативный опрос, информация об опросе.
	Poll *Poll `json:"poll,omitempty"`
	// Venue Сообщение — место проведения, информация о месте проведения. Для обратной совместимости, когда это поле установлено, также будет установлено поле.
	Venue *Venue `json:"venue,omitempty"`
	// Location Сообщение — общее местоположение, информация о местоположении.
	Location *Location `json:"location,omitempty"`
	// NewChatMembers Новые участники, добавленные в группу или супергруппу, и информация о них (сам бот может быть одним из этих участников).
	NewChatMembers []User `json:"new_chat_members,omitempty"`
	// LeftChatMember Участник был удалён из группы, информация о нём (этим участником может быть сам бот).
	LeftChatMember *User `json:"left_chat_member,omitempty"`
	// ChatOwnerLeft Служебное сообщение: владелец чата покинул чат.
	ChatOwnerLeft *ChatOwnerLeft `json:"chat_owner_left,omitempty"`
	// ChatOwnerChanged Служебное сообщение: владелец чата изменился.
	ChatOwnerChanged *ChatOwnerChanged `json:"chat_owner_changed,omitempty"`
	// NewChatTitle Название чата было изменено на это значение.
	NewChatTitle string `json:"new_chat_title,omitempty"`
	// NewChatPhoto Фотография чата была изменена на это значение.
	NewChatPhoto []PhotoSize `json:"new_chat_photo,omitempty"`
	// DeleteChatPhoto Служебное сообщение: фото чата удалено.
	DeleteChatPhoto bool `json:"delete_chat_photo,omitempty"`
	// GroupChatCreated Служебное сообщение: группа создана.
	GroupChatCreated bool `json:"group_chat_created,omitempty"`
	// SupergroupChatCreated Служебное сообщение: супергруппа создана. Это поле нельзя получить в сообщении, приходящем через обновления, потому что бот не может.
	SupergroupChatCreated bool `json:"supergroup_chat_created,omitempty"`
	// ChannelChatCreated Служебное сообщение: канал создан. Это поле нельзя получить в сообщении, приходящем через обновления, потому что бот не может быть.
	ChannelChatCreated bool `json:"channel_chat_created,omitempty"`
	// MessageAutoDeleteTimerChanged Служебное сообщение: изменены настройки таймера автоудаления в чате.
	MessageAutoDeleteTimerChanged *MessageAutoDeleteTimerChanged `json:"message_auto_delete_timer_changed,omitempty"`
	// MigrateToChatID Группа была перенесена в супергруппу с указанным идентификатором. Это число может иметь более 32 значащих бит, и некоторые языки.
	MigrateToChatID int64 `json:"migrate_to_chat_id,omitempty"`
	// MigrateFromChatID Супергруппа была перенесена из группы с указанным идентификатором. Это число может иметь более 32 значащих битов, и некоторые языки.
	MigrateFromChatID int64 `json:"migrate_from_chat_id,omitempty"`
	// PinnedMessage Указанное сообщение было закреплено. Учтите, что объект Message в этом поле не будет содержать дальнейших полей reply_to_message, даже если.
	PinnedMessage MaybeInaccessibleMessage `json:"pinned_message,omitempty"`
	// Invoice Сообщение — счёт на оплату, информация о счёте. Подробнее о платежах ».
	Invoice *Invoice `json:"invoice,omitempty"`
	// SuccessfulPayment Сообщение — служебное сообщение об успешном платеже, информация о платеже. Подробнее о платежах ».
	SuccessfulPayment *SuccessfulPayment `json:"successful_payment,omitempty"`
	// RefundedPayment Сообщение — служебное сообщение о возвращённом платеже, информация о платеже. Подробнее о платежах ».
	RefundedPayment *RefundedPayment `json:"refunded_payment,omitempty"`
	// UsersShared Служебное сообщение: пользователи переданы боту.
	UsersShared *UsersShared `json:"users_shared,omitempty"`
	// ChatShared Служебное сообщение: чат был передан боту.
	ChatShared *ChatShared `json:"chat_shared,omitempty"`
	// Gift Служебное сообщение: отправлен или получен обычный подарок.
	Gift *GiftInfo `json:"gift,omitempty"`
	// UniqueGift Служебное сообщение: отправлен или получен уникальный подарок.
	UniqueGift *UniqueGiftInfo `json:"unique_gift,omitempty"`
	// GiftUpgradeSent Служебное сообщение: после отправки подарка куплено улучшение подарка.
	GiftUpgradeSent *GiftInfo `json:"gift_upgrade_sent,omitempty"`
	// ConnectedWebsite Доменное имя вебсайта, на котором пользователь вошёл в систему. Подробнее о Telegram Login ».
	ConnectedWebsite string `json:"connected_website,omitempty"`
	// WriteAccessAllowed Служебное сообщение: пользователь разрешил боту писать сообщения после добавления его в меню вложений или боковое меню, запуска.
	WriteAccessAllowed *WriteAccessAllowed `json:"write_access_allowed,omitempty"`
	// PassportData Данные Telegram Passport.
	PassportData *PassportData `json:"passport_data,omitempty"`
	// ProximityAlertTriggered Служебное сообщение: пользователь в чате вызвал оповещение о близости другого пользователя при передаче геопозиции в реальном времени.
	ProximityAlertTriggered *ProximityAlertTriggered `json:"proximity_alert_triggered,omitempty"`
	// BoostAdded Служебное сообщение: пользователь сделал буст чата.
	BoostAdded *ChatBoostAdded `json:"boost_added,omitempty"`
	// ChatBackgroundSet Служебное сообщение: установлен фон чата.
	ChatBackgroundSet *ChatBackground `json:"chat_background_set,omitempty"`
	// ChecklistTasksDone Служебное сообщение: некоторые задачи в чек-листе отмечены выполненными или невыполненными.
	ChecklistTasksDone *ChecklistTasksDone `json:"checklist_tasks_done,omitempty"`
	// ChecklistTasksAdded Служебное сообщение: задачи добавлены в чек-лист.
	ChecklistTasksAdded *ChecklistTasksAdded `json:"checklist_tasks_added,omitempty"`
	// CommunityChatAdded Служебное сообщение: чат или бот добавлен в сообщество.
	CommunityChatAdded *CommunityChatAdded `json:"community_chat_added,omitempty"`
	// CommunityChatJoined Служебное сообщение: пользователь из сообщества присоединился к чату.
	CommunityChatJoined *CommunityChatJoined `json:"community_chat_joined,omitempty"`
	// CommunityChatRemoved Служебное сообщение: чат или бот удалён из сообщества.
	CommunityChatRemoved CommunityChatRemoved `json:"community_chat_removed,omitempty"`
	// DirectMessagePriceChanged Служебное сообщение: цена платных сообщений в соответствующем чате прямых сообщений канала изменилась.
	DirectMessagePriceChanged *DirectMessagePriceChanged `json:"direct_message_price_changed,omitempty"`
	// ForumTopicCreated Служебное сообщение: тема форума создана.
	ForumTopicCreated *ForumTopicCreated `json:"forum_topic_created,omitempty"`
	// ForumTopicEdited Служебное сообщение: тема форума изменена.
	ForumTopicEdited *ForumTopicEdited `json:"forum_topic_edited,omitempty"`
	// ForumTopicClosed Служебное сообщение: тема форума закрыта.
	ForumTopicClosed ForumTopicClosed `json:"forum_topic_closed,omitempty"`
	// ForumTopicReopened Служебное сообщение: тема форума снова открыта.
	ForumTopicReopened ForumTopicReopened `json:"forum_topic_reopened,omitempty"`
	// GeneralForumTopicHidden Служебное сообщение: тема форума 'General' скрыта.
	GeneralForumTopicHidden GeneralForumTopicHidden `json:"general_forum_topic_hidden,omitempty"`
	// GeneralForumTopicUnhidden Служебное сообщение: тема форума 'General' показана.
	GeneralForumTopicUnhidden GeneralForumTopicUnhidden `json:"general_forum_topic_unhidden,omitempty"`
	// GiveawayCreated Служебное сообщение: создан запланированный розыгрыш.
	GiveawayCreated *GiveawayCreated `json:"giveaway_created,omitempty"`
	// Giveaway Сообщение является запланированным сообщением розыгрыша.
	Giveaway *Giveaway `json:"giveaway,omitempty"`
	// GiveawayWinners Розыгрыш с публичными победителями завершён.
	GiveawayWinners *GiveawayWinners `json:"giveaway_winners,omitempty"`
	// GiveawayCompleted Служебное сообщение: розыгрыш без публичных победителей завершён.
	GiveawayCompleted *GiveawayCompleted `json:"giveaway_completed,omitempty"`
	// ManagedBotCreated Служебное сообщение: пользователь создал бота, которым будет управлять текущий бот.
	ManagedBotCreated *ManagedBotCreated `json:"managed_bot_created,omitempty"`
	// PaidMessagePriceChanged Служебное сообщение: цена платных сообщений изменилась в чате.
	PaidMessagePriceChanged *PaidMessagePriceChanged `json:"paid_message_price_changed,omitempty"`
	// PaidMessagesWaived Служебное сообщение: отправитель сообщения использовал ссылку другого пользователя, позволяющую отправлять сообщения пользователю без.
	PaidMessagesWaived PaidMessagesWaived `json:"paid_messages_waived,omitempty"`
	// PollOptionAdded Служебное сообщение: вариант ответа добавлен в опрос.
	PollOptionAdded *PollOptionAdded `json:"poll_option_added,omitempty"`
	// PollOptionDeleted Служебное сообщение: вариант ответа удалён из опроса.
	PollOptionDeleted *PollOptionDeleted `json:"poll_option_deleted,omitempty"`
	// SuggestedPostApproved Служебное сообщение: предложенная публикация одобрена.
	SuggestedPostApproved *SuggestedPostApproved `json:"suggested_post_approved,omitempty"`
	// SuggestedPostApprovalFailed Служебное сообщение: одобрение предложенной публикации не удалось.
	SuggestedPostApprovalFailed *SuggestedPostApprovalFailed `json:"suggested_post_approval_failed,omitempty"`
	// SuggestedPostDeclined Служебное сообщение: предложенная публикация отклонена.
	SuggestedPostDeclined *SuggestedPostDeclined `json:"suggested_post_declined,omitempty"`
	// SuggestedPostPaid Служебное сообщение: получена оплата за предложенную публикацию.
	SuggestedPostPaid *SuggestedPostPaid `json:"suggested_post_paid,omitempty"`
	// SuggestedPostRefunded Служебное сообщение: оплата за предложенную публикацию возвращена.
	SuggestedPostRefunded *SuggestedPostRefunded `json:"suggested_post_refunded,omitempty"`
	// TonWalletTransfer Служебное сообщение: перевод с кошелька TON.
	TonWalletTransfer *TonWalletTransfer `json:"ton_wallet_transfer,omitempty"`
	// VideoChatScheduled Служебное сообщение: видеочат запланирован.
	VideoChatScheduled *VideoChatScheduled `json:"video_chat_scheduled,omitempty"`
	// VideoChatStarted Служебное сообщение: видеочат начат.
	VideoChatStarted *VideoChatStarted `json:"video_chat_started,omitempty"`
	// VideoChatEnded Служебное сообщение: видеочат завершён.
	VideoChatEnded *VideoChatEnded `json:"video_chat_ended,omitempty"`
	// VideoChatParticipantsInvited Служебное сообщение: новые участники приглашены в видеочат.
	VideoChatParticipantsInvited *VideoChatParticipantsInvited `json:"video_chat_participants_invited,omitempty"`
	// WebAppData Служебное сообщение: данные, отправленные веб-приложением.
	WebAppData *WebAppData `json:"web_app_data,omitempty"`
	// ReplyMarkup Встроенная клавиатура, прикреплённая к сообщению. Кнопки `login_url ` представлены как обычные кнопки `url `.
	ReplyMarkup ReplyMarkup `json:"reply_markup,omitempty"`
}

// MessageID Этот объект представляет уникальный идентификатор сообщения.
type MessageID struct {
	// MessageID Уникальный идентификатор сообщения. В отдельных случаях (например, сообщение с видео, отправленное в большой чат) сервер может автоматически.
	MessageID int64 `json:"message_id"`
}

// InaccessibleMessage Этот объект описывает сообщение, которое было удалено или иным образом недоступно боту.
type InaccessibleMessage struct {
	// Chat Чат, которому принадлежало сообщение.
	Chat Chat `json:"chat"`
	// MessageID Уникальный идентификатор сообщения внутри чата.
	MessageID int64 `json:"message_id"`
	// Date Всегда 0. Поле можно использовать для различения обычных и недоступных сообщений.
	Date Time `json:"date"`
}

// MessageEntity Этот объект представляет одну специальную сущность в текстовом сообщении. Например, хэштеги, имена пользователей, URL и т. д.
type MessageEntity struct {
	// Type Тип сущности. В настоящее время может быть “mention” ( `@username `), “hashtag” ( `#hashtag `или `#hashtag@chatusername `), “cashtag” ( `$USD `или.
	Type string `json:"type"`
	// Offset Смещение в кодовых единицах UTF-16 до начала сущности.
	Offset int32 `json:"offset"`
	// Length Длина сущности в кодовых единицах UTF-16.
	Length int64 `json:"length"`
	// URL Только для “text_link” — URL, который откроется после нажатия пользователем на текст.
	URL string `json:"url,omitempty"`
	// User Только для “text_mention” — упомянутый пользователь.
	User *User `json:"user,omitempty"`
	// Language Только для “pre” — язык программирования текста сущности.
	Language string `json:"language,omitempty"`
	// CustomEmojiID Только для “custom_emoji” — уникальный идентификатор кастомного эмодзи. Используйте getCustomEmojiStickers, чтобы получить полную информацию о.
	CustomEmojiID string `json:"custom_emoji_id,omitempty"`
	// UnixTime Только для “date_time” — Unix-время, связанное с сущностью.
	UnixTime int64 `json:"unix_time,omitempty"`
	// DateTimeFormat Только для “date_time” — строка, определяющая формат даты и времени. Подробнее см. форматирование сущностей даты и времени.
	DateTimeFormat string `json:"date_time_format,omitempty"`
}

// TextQuote Этот объект содержит информацию о цитируемой части сообщения, на которое отвечает данное сообщение.
type TextQuote struct {
	// Text Текст цитируемой части сообщения, на которое даётся ответ данным сообщением; может быть пустым, если цитата выбрана из расширенного сообщения.
	Text string `json:"text"`
	// Entities Специальные сущности, которые встречаются в цитате. В настоящее время в цитатах сохраняются только сущности bold , italic , underline ,.
	Entities []MessageEntity `json:"entities,omitempty"`
	// RichTexts Расширенный текст цитаты, если она была выбрана из расширенного сообщения. Может содержать только обычный текст, RichTextBold, RichTextItalic,.
	RichTexts []RichText `json:"rich_texts,omitempty"`
	// Position Приблизительная позиция цитаты в исходном сообщении в кодовых единицах UTF-16, как указано отправителем. Для цитат из расширенных сообщений это.
	Position int64 `json:"position"`
	// IsManual Истина, если цитата была выбрана вручную отправителем сообщения. В противном случае цитата была добавлена автоматически сервером.
	IsManual bool `json:"is_manual,omitempty"`
}

// ExternalReplyInfo Этот объект содержит информацию о сообщении, на которое отвечают, которое может происходить из другого чата или темы форума.
type ExternalReplyInfo struct {
	// Origin Происхождение сообщения, на которое отвечает данное сообщение.
	Origin MessageOrigin `json:"origin"`
	// Chat Чат, которому принадлежит исходное сообщение. Доступно только если чат является супергруппой или каналом.
	Chat *Chat `json:"chat,omitempty"`
	// MessageID Уникальный идентификатор сообщения внутри исходного чата. Доступно только если исходный чат является супергруппой или каналом.
	MessageID int64 `json:"message_id,omitempty"`
	// LinkPreviewOptions Параметры, используемые для генерации предпросмотра ссылок для исходного сообщения, если это текстовое сообщение.
	LinkPreviewOptions *LinkPreviewOptions `json:"link_preview_options,omitempty"`
	// Animation Сообщение — анимация, информация об анимации.
	Animation *Animation `json:"animation,omitempty"`
	// Audio Сообщение — аудиофайл, информация о файле.
	Audio *Audio `json:"audio,omitempty"`
	// Document Сообщение — обычный файл, информация о файле.
	Document *Document `json:"document,omitempty"`
	// LivePhoto Сообщение — живое фото, информация о живом фото.
	LivePhoto *LivePhoto `json:"live_photo,omitempty"`
	// PaidMedia Сообщение содержит платное медиа; информация о платном медиа.
	PaidMedia *PaidMediaInfo `json:"paid_media,omitempty"`
	// Photo Сообщение — фото, доступные размеры фото.
	Photo []PhotoSize `json:"photo,omitempty"`
	// Sticker Сообщение — стикер, информация о стикере.
	Sticker *Sticker `json:"sticker,omitempty"`
	// Story Сообщение — пересланная история.
	Story *Story `json:"story,omitempty"`
	// Video Сообщение — видео, информация о видео.
	Video *Video `json:"video,omitempty"`
	// VideoNote Сообщение — видеозаметка, информация о видеосообщении.
	VideoNote *VideoNote `json:"video_note,omitempty"`
	// Voice Сообщение — голосовое сообщение, информация о файле.
	Voice *Voice `json:"voice,omitempty"`
	// Widget Сообщение — HTML-виджет, информация о виджете.
	Widget *Widget `json:"widget,omitempty"`
	// HasMediaSpoiler Истина, если медиа сообщения закрыто анимацией спойлера.
	HasMediaSpoiler bool `json:"has_media_spoiler,omitempty"`
	// Checklist Сообщение — чек-лист.
	Checklist *Checklist `json:"checklist,omitempty"`
	// Contact Сообщение — общий контакт, информация о контакте.
	Contact *Contact `json:"contact,omitempty"`
	// Dice Сообщение — игральная кость со случайным значением.
	Dice *Dice `json:"dice,omitempty"`
	// Game Сообщение — игра, информация об игре. Подробнее об играх ».
	Game *Game `json:"game,omitempty"`
	// Giveaway Сообщение — запланированный розыгрыш, информация о розыгрыше.
	Giveaway *Giveaway `json:"giveaway,omitempty"`
	// GiveawayWinners Розыгрыш с публичными победителями завершён.
	GiveawayWinners *GiveawayWinners `json:"giveaway_winners,omitempty"`
	// Invoice Сообщение — счёт на оплату, информация о счёте. Подробнее о платежах ».
	Invoice *Invoice `json:"invoice,omitempty"`
	// Location Сообщение — общее местоположение, информация о местоположении.
	Location *Location `json:"location,omitempty"`
	// Poll Сообщение — нативный опрос, информация об опросе.
	Poll *Poll `json:"poll,omitempty"`
	// Venue Сообщение — место проведения, информация о месте проведения.
	Venue *Venue `json:"venue,omitempty"`
}

// ReplyParameters Описывает параметры ответа для отправляемого сообщения.
type ReplyParameters struct {
	// MessageID Идентификатор сообщения, на которое будет дан ответ в текущем чате или в чате chat_id, если он указан. Обязателен, если ephemeral_message_id не.
	MessageID int64 `json:"message_id,omitempty"`
	// ChatID Если сообщение, на которое даётся ответ, из другого чата, — уникальный идентификатор чата или имя пользователя бота, супергруппы или канала в формате.
	ChatID ChatID `json:"chat_id,omitempty"`
	// EphemeralMessageID Идентификатор входящего эфемерного сообщения, на которое будет дан ответ в текущем чате. Ответ на эфемерное сообщение сам должен быть.
	EphemeralMessageID int64 `json:"ephemeral_message_id,omitempty"`
	// AllowSendingWithoutReply Передайте Истина, если сообщение следует отправить, даже если указанное сообщение, на которое нужно ответить, не найдено. Всегда.
	AllowSendingWithoutReply bool `json:"allow_sending_without_reply,omitempty"`
	// Quote Цитируемая часть сообщения, на которое даётся ответ; 0-1024 символов после разбора сущностей. Цитата должна быть точной подстрокой сообщения, на.
	Quote string `json:"quote,omitempty"`
	// QuoteParseMode Режим разбора сущностей в цитате. Подробнее см. параметры форматирования.
	QuoteParseMode string `json:"quote_parse_mode,omitempty"`
	// QuoteEntities Сериализованный в JSON список специальных сущностей, встречающихся в цитате. Можно указать вместо quote_parse_mode .
	QuoteEntities []MessageEntity `json:"quote_entities,omitempty"`
	// QuoteRichTexts Сериализованный в JSON список цитируемых частей расширенного сообщения, на которое отвечают. Должен содержать один элемент для каждого.
	QuoteRichTexts []RichText `json:"quote_rich_texts,omitempty"`
	// QuotePosition Позиция цитаты в исходном сообщении в кодовых единицах UTF-16. Для цитат из расширенных сообщений это позиция в тексте, образованном.
	QuotePosition int64 `json:"quote_position,omitempty"`
	// ChecklistTaskID Идентификатор конкретной задачи чек-листа, на которую нужно ответить.
	ChecklistTaskID int64 `json:"checklist_task_id,omitempty"`
	// PollOptionID Постоянный идентификатор конкретного варианта опроса, на который нужно ответить.
	PollOptionID string `json:"poll_option_id,omitempty"`
}

// EphemeralMessageParameters Описывает параметры эфемерного сообщения, которое нужно отправить.
type EphemeralMessageParameters struct {
	// ReceiverUserID Идентификатор пользователя, который получит сообщение; обязателен, если только сообщение не отправляется как эфемерный ответ на запрос.
	ReceiverUserID int64 `json:"receiver_user_id,omitempty"`
	// CallbackQueryID Идентификатор запроса обратного вызова, вызвавшего сообщение, если есть. Если указан, а receiver_user_id не указан, сообщение отправляется.
	CallbackQueryID string `json:"callback_query_id,omitempty"`
	// ReplaceCallbackQueryMessage Передайте Истина, если эфемерное сообщение должно показываться вместо исходного сообщения. Должно быть Ложь для запросов.
	ReplaceCallbackQueryMessage bool `json:"replace_callback_query_message,omitempty"`
}

// MessageOriginUser Сообщение изначально отправил известный пользователь.
type MessageOriginUser struct {
	// Type Тип источника сообщения, всегда “user”.
	Type string `json:"type"`
	// Date Дата первоначальной отправки сообщения в формате Unix-времени.
	Date Time `json:"date"`
	// SenderUser Пользователь, изначально отправивший сообщение.
	SenderUser User `json:"sender_user"`
}

// MessageOriginHiddenUser Сообщение изначально отправил неизвестный пользователь.
type MessageOriginHiddenUser struct {
	// Type Тип источника сообщения, всегда “hidden_user”.
	Type string `json:"type"`
	// Date Дата первоначальной отправки сообщения в формате Unix-времени.
	Date Time `json:"date"`
	// SenderUserName Имя пользователя, который изначально отправил сообщение.
	SenderUserName string `json:"sender_user_name"`
}

// MessageOriginChat Сообщение изначально отправили от имени чата в групповой чат.
type MessageOriginChat struct {
	// Type Тип источника сообщения, всегда “chat”.
	Type string `json:"type"`
	// Date Дата первоначальной отправки сообщения в формате Unix-времени.
	Date Time `json:"date"`
	// SenderChat Чат, изначально отправивший сообщение.
	SenderChat Chat `json:"sender_chat"`
	// AuthorSignature Для сообщений, изначально отправленных анонимным администратором чата, — подпись автора исходного сообщения.
	AuthorSignature string `json:"author_signature,omitempty"`
}

// MessageOriginChannel Сообщение изначально отправили в чат канала.
type MessageOriginChannel struct {
	// Type Тип источника сообщения, всегда “channel”.
	Type string `json:"type"`
	// Date Дата первоначальной отправки сообщения в формате Unix-времени.
	Date Time `json:"date"`
	// Chat Канал, в который сообщение было изначально отправлено.
	Chat Chat `json:"chat"`
	// MessageID Уникальный идентификатор сообщения внутри чата.
	MessageID int64 `json:"message_id"`
	// AuthorSignature Подпись автора исходной публикации.
	AuthorSignature string `json:"author_signature,omitempty"`
}

// ProximityAlertTriggered Этот объект представляет содержимое служебного сообщения, отправляемого, когда пользователь в чате вызывает оповещение о близости,.
type ProximityAlertTriggered struct {
	// Traveler Пользователь, вызвавший оповещение.
	Traveler User `json:"traveler"`
	// Watcher Пользователь, установивший оповещение.
	Watcher User `json:"watcher"`
	// Distance Расстояние между пользователями.
	Distance int64 `json:"distance"`
}

// MessageAutoDeleteTimerChanged Этот объект представляет служебное сообщение об изменении настроек таймера автоудаления.
type MessageAutoDeleteTimerChanged struct {
	// MessageAutoDeleteTime Новое время автоудаления сообщений в чате; в секундах.
	MessageAutoDeleteTime int64 `json:"message_auto_delete_time"`
}

// ManagedBotCreated Этот объект содержит информацию о боте, созданном для управления текущим ботом.
type ManagedBotCreated struct {
	// Bot Информация о боте. Токен бота можно получить с помощью метода getManagedBotToken .
	Bot User `json:"bot"`
}

// ManagedBotUpdated Этот объект содержит информацию о создании, обновлении токена или обновлении владельца бота, которым управляет текущий бот.
type ManagedBotUpdated struct {
	// User Пользователь, создавший бота.
	User User `json:"user"`
	// Bot Информация о боте. Токен бота можно получить с помощью метода getManagedBotToken .
	Bot User `json:"bot"`
}

// BotSubscriptionUpdated Этот объект содержит информацию об изменениях подписки пользователя на оплату текущему боту.
type BotSubscriptionUpdated struct {
	// User Пользователь, оформивший подписку на платежи в пользу бота.
	User User `json:"user"`
	// InvoicePayload Указанная ботом полезная нагрузка счёта.
	InvoicePayload string `json:"invoice_payload"`
	// State Новое состояние подписки. Сейчас может быть одним из: “canceled”, если пользователь отменил подписку, “active”, если пользователь повторно включил.
	State string `json:"state"`
}

// MessageGenerationStopped Этот объект описывает обновление о прекращении пользователем генерации сообщений.
type MessageGenerationStopped struct {
	// Chat Чат, в котором генерируется сообщение.
	Chat Chat `json:"chat"`
	// MessageThreadID Уникальный идентификатор треда сообщений, в котором генерируется сообщение.
	MessageThreadID int64 `json:"message_thread_id,omitempty"`
	// DraftID Уникальный идентификатор остановленного черновика сообщения.
	DraftID int64 `json:"draft_id"`
}

// ChatBoostAdded Этот объект представляет служебное сообщение о бусте чата пользователем.
type ChatBoostAdded struct {
	// BoostCount Количество бустов, добавленных пользователем.
	BoostCount int64 `json:"boost_count"`
}

// ChatShared Этот объект содержит информацию о чате, который был отправлен боту с помощью кнопки KeyboardButtonRequestChat.
type ChatShared struct {
	// RequestID Идентификатор запроса.
	RequestID int64 `json:"request_id"`
	// ChatID Идентификатор общего чата. Это число может иметь более 32 значащих битов, и некоторые языки программирования могут испытывать трудности/скрытые.
	ChatID int64 `json:"chat_id"`
	// Title Название чата, если название было запрошено ботом.
	Title string `json:"title,omitempty"`
	// Username Юзернейм чата, если юзернейм был запрошен ботом и доступен.
	Username string `json:"username,omitempty"`
	// Photo Доступные размеры фотографии чата, если фотография была запрошена ботом.
	Photo []PhotoSize `json:"photo,omitempty"`
}

// WriteAccessAllowed Этот объект представляет служебное сообщение о том, что пользователь разрешил боту писать сообщения после добавления его в меню вложений,.
type WriteAccessAllowed struct {
	// FromRequest True , если доступ был предоставлен после того, как пользователь принял явный запрос от Web App, отправленный методом requestWriteAccess.
	FromRequest bool `json:"from_request,omitempty"`
	// WebAppName Имя Web App, если доступ был предоставлен при запуске Web App по ссылке.
	WebAppName string `json:"web_app_name,omitempty"`
	// FromAttachmentMenu True , если доступ был предоставлен, когда бот был добавлен в меню вложений или боковое меню.
	FromAttachmentMenu bool `json:"from_attachment_menu,omitempty"`
	// Inviter Владелец бота, если доступ был предоставлен, когда владелец пригласил пользователя в личный чат с ботом. Владельцы ботов могут приглашать до 10.
	Inviter *User `json:"inviter,omitempty"`
}

// VideoChatScheduled Этот объект представляет служебное сообщение о запланированном видеочате в чате.
type VideoChatScheduled struct {
	// StartDate Момент времени (Unix timestamp), когда видеоконференцию должен запустить администратор чата.
	StartDate int64 `json:"start_date"`
}

// VideoChatStarted Этот объект представляет служебное сообщение о начавшемся видеочате в чате. В настоящее время не содержит информации.
type VideoChatStarted struct {
}

// VideoChatEnded Этот объект представляет служебное сообщение о завершившемся видеочате в чате.
type VideoChatEnded struct {
	// Duration Длительность видеозвонка в секундах.
	Duration int32 `json:"duration"`
}

// VideoChatParticipantsInvited Этот объект представляет служебное сообщение о новых участниках, приглашённых в видеочат.
type VideoChatParticipantsInvited struct {
	// Users Новые участники, приглашённые в видеочат.
	Users []User `json:"users"`
}

// GiveawayCreated Этот объект представляет служебное сообщение о создании запланированного розыгрыша.
type GiveawayCreated struct {
	// PrizeStarCount Число Telegram Stars, которое нужно разделить между победителями розыгрыша; только для розыгрышей Telegram Stars.
	PrizeStarCount int64 `json:"prize_star_count,omitempty"`
}

// Giveaway Этот объект представляет сообщение о запланированном розыгрыше.
type Giveaway struct {
	// Chats Список чатов, в которые пользователь должен вступить для участия в розыгрыше.
	Chats []Chat `json:"chats"`
	// WinnersSelectionDate Момент времени (Unix timestamp), когда будут выбраны победители розыгрыша.
	WinnersSelectionDate int64 `json:"winners_selection_date"`
	// WinnerCount Число пользователей, которых нужно выбрать победителями розыгрыша.
	WinnerCount int64 `json:"winner_count"`
	// OnlyNewMembers True , если участвовать в розыгрыше должны только пользователи, вступающие в чаты после начала розыгрыша.
	OnlyNewMembers bool `json:"only_new_members,omitempty"`
	// HasPublicWinners Истина, если список победителей розыгрыша будет виден всем.
	HasPublicWinners bool `json:"has_public_winners,omitempty"`
	// PrizeDescription Описание дополнительного приза розыгрыша.
	PrizeDescription string `json:"prize_description,omitempty"`
	// CountryCodes Список двухбуквенных кодов стран ISO 3166-1 alpha-2, указывающих страны, из которых должны быть подходящие пользователи розыгрыша. Если пусто,.
	CountryCodes []string `json:"country_codes,omitempty"`
	// PrizeStarCount Число Telegram Stars, которое нужно разделить между победителями розыгрыша; только для розыгрышей Telegram Stars.
	PrizeStarCount int64 `json:"prize_star_count,omitempty"`
	// PremiumSubscriptionMonthCount Число месяцев, в течение которых будет активна подписка Telegram Premium, выигранная в розыгрыше; только для розыгрышей.
	PremiumSubscriptionMonthCount int64 `json:"premium_subscription_month_count,omitempty"`
}

// GiveawayWinners Этот объект представляет сообщение о завершении розыгрыша с публичными победителями.
type GiveawayWinners struct {
	// Chat Чат, создавший розыгрыш.
	Chat Chat `json:"chat"`
	// GiveawayMessageID Идентификатор сообщения с розыгрышем в чате.
	GiveawayMessageID int64 `json:"giveaway_message_id"`
	// WinnersSelectionDate Момент времени (Unix timestamp), когда были выбраны победители розыгрыша.
	WinnersSelectionDate int64 `json:"winners_selection_date"`
	// WinnerCount Общее количество победителей розыгрыша.
	WinnerCount int64 `json:"winner_count"`
	// Winners Список до 100 победителей розыгрыша.
	Winners []User `json:"winners"`
	// AdditionalChatCount Число других чатов, в которые пользователь должен был вступить, чтобы участвовать в розыгрыше.
	AdditionalChatCount int64 `json:"additional_chat_count,omitempty"`
	// PrizeStarCount Число Telegram Stars, разделённых между победителями розыгрыша; только для розыгрышей Telegram Stars.
	PrizeStarCount int64 `json:"prize_star_count,omitempty"`
	// PremiumSubscriptionMonthCount Число месяцев, в течение которых будет активна подписка Telegram Premium, выигранная в розыгрыше; только для розыгрышей.
	PremiumSubscriptionMonthCount int64 `json:"premium_subscription_month_count,omitempty"`
	// UnclaimedPrizeCount Количество нераспределённых призов.
	UnclaimedPrizeCount int64 `json:"unclaimed_prize_count,omitempty"`
	// OnlyNewMembers True , если участвовать в розыгрыше могли только пользователи, вступившие в чаты после начала розыгрыша.
	OnlyNewMembers bool `json:"only_new_members,omitempty"`
	// WasRefunded Истина, если розыгрыш был отменён, поскольку оплата за него была возвращена.
	WasRefunded bool `json:"was_refunded,omitempty"`
	// PrizeDescription Описание дополнительного приза розыгрыша.
	PrizeDescription string `json:"prize_description,omitempty"`
}

// GiveawayCompleted Этот объект представляет служебное сообщение о завершении розыгрыша без публичных победителей.
type GiveawayCompleted struct {
	// WinnerCount Количество победителей в розыгрыше.
	WinnerCount int64 `json:"winner_count"`
	// UnclaimedPrizeCount Количество нераспределённых призов.
	UnclaimedPrizeCount int64 `json:"unclaimed_prize_count,omitempty"`
	// GiveawayMessage Сообщение с завершённым розыгрышем, если оно не было удалено.
	GiveawayMessage *Message `json:"giveaway_message,omitempty"`
	// IsStarGiveaway Истина, если розыгрыш является розыгрышем Telegram Stars. В противном случае, в настоящее время, розыгрыш является розыгрышем Telegram.
	IsStarGiveaway bool `json:"is_star_giveaway,omitempty"`
}

// DirectMessagesTopic Описывает тему чата прямых сообщений.
type DirectMessagesTopic struct {
	// TopicID Уникальный идентификатор темы. Это число может иметь более 32 значащих бит, и некоторым языкам программирования может быть трудно/без явных ошибок.
	TopicID int64 `json:"topic_id"`
	// User Информация о пользователе, создавшем тему. В настоящее время всегда присутствует.
	User *User `json:"user,omitempty"`
}

// CallbackQuery Этот объект представляет входящий запрос обратного вызова от кнопки обратного вызова во встроенной клавиатуре или в сообщении с расширенным.
type CallbackQuery struct {
	// ID Уникальный идентификатор этого запроса.
	ID string `json:"id"`
	// From Отправитель.
	From User `json:"from"`
	// Message Сообщение, отправленное ботом с кнопкой обратного вызова, инициировавшей запрос.
	Message MaybeInaccessibleMessage `json:"message,omitempty"`
	// InlineMessageID Идентификатор сообщения, отправленного ботом во встроенном режиме и инициировавшего запрос. Также может присутствовать для сообщений,.
	InlineMessageID string `json:"inline_message_id,omitempty"`
	// ChatInstance Глобальный идентификатор, однозначно соответствующий чату, в который было отправлено сообщение с кнопкой обратного вызова. Полезен для рекордов.
	ChatInstance string `json:"chat_instance"`
	// Data Данные, связанные с кнопкой обратного вызова. Обратите внимание, что сообщение, породившее запрос, может не содержать кнопок обратного вызова с этими.
	Data string `json:"data,omitempty"`
	// GameShortName Краткое название игры для возврата, служит уникальным идентификатором игры.
	GameShortName string `json:"game_short_name,omitempty"`
}

// MessageReactionUpdated Этот объект представляет изменение пользователем реакции на сообщение.
type MessageReactionUpdated struct {
	// Chat Чат, содержащий сообщение, на которое пользователь отреагировал.
	Chat Chat `json:"chat"`
	// MessageID Уникальный идентификатор сообщения внутри чата.
	MessageID int64 `json:"message_id"`
	// User Пользователь, изменивший реакцию, если пользователь не анонимен.
	User *User `json:"user,omitempty"`
	// ActorChat Чат, от имени которого была изменена реакция, если пользователь анонимен.
	ActorChat *Chat `json:"actor_chat,omitempty"`
	// Date Дата изменения в формате Unix-времени.
	Date Time `json:"date"`
	// OldReaction Предыдущий список типов реакций, установленных пользователем.
	OldReaction []ReactionType `json:"old_reaction"`
	// NewReaction Новый список типов реакций, установленных пользователем.
	NewReaction []ReactionType `json:"new_reaction"`
}

// MessageReactionCountUpdated Этот объект представляет изменения реакций на сообщение с анонимными реакциями.
type MessageReactionCountUpdated struct {
	// Chat Чат, содержащий сообщение.
	Chat Chat `json:"chat"`
	// MessageID Уникальный идентификатор сообщения внутри чата.
	MessageID int64 `json:"message_id"`
	// Date Дата изменения в формате Unix-времени.
	Date Time `json:"date"`
	// Reactions Список реакций, присутствующих на сообщении.
	Reactions []ReactionCount `json:"reactions"`
}

// ChatBoostSourcePremium Буст получен подпиской на Telegram Premium или подарком подписки Telegram Premium другому пользователю.
type ChatBoostSourcePremium struct {
	// Source Источник буста, всегда “premium”.
	Source string `json:"source"`
	// User Пользователь, сделавший буст чата.
	User User `json:"user"`
}

// ChatBoostSourceGiftCode Буст получен созданием кодов подарков Telegram Premium для буста чата. Каждый такой код бустит чат 4 раза на срок соответствующей.
type ChatBoostSourceGiftCode struct {
	// Source Источник буста, всегда “gift_code”.
	Source string `json:"source"`
	// User Пользователь, для которого был создан код подарка.
	User User `json:"user"`
}

// ChatBoostSourceGiveaway Буст получен созданием розыгрыша Telegram Premium или Telegram Star. Это бустит чат 4 раза на срок соответствующей подписки Telegram.
type ChatBoostSourceGiveaway struct {
	// Source Источник буста, всегда “giveaway”.
	Source string `json:"source"`
	// GiveawayMessageID Идентификатор сообщения в чате с розыгрышем; сообщение могло быть уже удалено. Может быть 0, если сообщение ещё не отправлено.
	GiveawayMessageID int64 `json:"giveaway_message_id"`
	// User Пользователь, выигравший приз в розыгрыше, если таковой имеется; только для розыгрышей Telegram Premium.
	User *User `json:"user,omitempty"`
	// PrizeStarCount Число Telegram Stars, которое нужно разделить между победителями розыгрыша; только для розыгрышей Telegram Stars.
	PrizeStarCount int64 `json:"prize_star_count,omitempty"`
	// IsUnclaimed Истина, если розыгрыш был завершён, но не было пользователя, выигравшего приз.
	IsUnclaimed bool `json:"is_unclaimed,omitempty"`
}

// ChatBoost Этот объект содержит информацию о бусте чата.
type ChatBoost struct {
	// BoostID Уникальный идентификатор буста.
	BoostID string `json:"boost_id"`
	// AddDate Момент времени (Unix timestamp), когда чат был бустирован.
	AddDate int64 `json:"add_date"`
	// ExpirationDate Момент времени (Unix timestamp), когда буст автоматически истечёт, если подписка Telegram Premium бустера не будет продлена.
	ExpirationDate int64 `json:"expiration_date"`
	// Source Источник добавленного буста.
	Source ChatBoostSource `json:"source"`
}

// ChatBoostUpdated Этот объект представляет буст, добавленный в чат или изменённый.
type ChatBoostUpdated struct {
	// Chat Чат, получивший буст.
	Chat Chat `json:"chat"`
	// Boost Информация о бусте чата.
	Boost ChatBoost `json:"boost"`
}

// ChatBoostRemoved Этот объект представляет буст, удалённый из чата.
type ChatBoostRemoved struct {
	// Chat Чат, получивший буст.
	Chat Chat `json:"chat"`
	// BoostID Уникальный идентификатор буста.
	BoostID string `json:"boost_id"`
	// RemoveDate Момент времени (Unix timestamp), когда буст был удалён.
	RemoveDate int64 `json:"remove_date"`
	// Source Источник удалённого буста.
	Source ChatBoostSource `json:"source"`
}

// PaidMediaPurchased Этот объект содержит информацию о покупке платного медиа.
type PaidMediaPurchased struct {
	// From Пользователь, купивший медиаконтент.
	From User `json:"from"`
	// PaidMediaPayload Указанная ботом полезная нагрузка платного медиа.
	PaidMediaPayload string `json:"paid_media_payload"`
}

// UnmarshalJSON Десериализация объекта CallbackQuery с union-полями.
//
//goland:noinspection GoErrorStringFormat
func (cbq *CallbackQuery) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "CallbackQuery: не удалось разобрать union-поле %s: %v."
	type callbackQueryAlias CallbackQuery
	var (
		aux = struct {
			Message json.RawMessage `json:"message"`
			*callbackQueryAlias
		}{callbackQueryAlias: (*callbackQueryAlias)(cbq)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Message) > 0 {
		if cbq.Message, err = unmarshalMaybeInaccessibleMessage(aux.Message); err != nil {
			err = fmt.Errorf(errTemplate, "message", err)
			return
		}
	}

	return
}

// UnmarshalJSON Десериализация объекта ChatBoost с union-полями.
//
//goland:noinspection DuplicatedCode,GoErrorStringFormat
func (cb *ChatBoost) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "ChatBoost: не удалось разобрать union-поле %s: %v."
	type chatBoostAlias ChatBoost
	var (
		aux = struct {
			Source json.RawMessage `json:"source"`
			*chatBoostAlias
		}{chatBoostAlias: (*chatBoostAlias)(cb)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Source) > 0 {
		if cb.Source, err = unmarshalChatBoostSource(aux.Source); err != nil {
			err = fmt.Errorf(errTemplate, "source", err)
			return
		}
	}

	return
}

// UnmarshalJSON Десериализация объекта ChatBoostRemoved с union-полями.
//
//goland:noinspection DuplicatedCode,GoErrorStringFormat
func (cbr *ChatBoostRemoved) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "ChatBoostRemoved: не удалось разобрать union-поле %s: %v."
	type chatBoostRemovedAlias ChatBoostRemoved
	var (
		aux = struct {
			Source json.RawMessage `json:"source"`
			*chatBoostRemovedAlias
		}{chatBoostRemovedAlias: (*chatBoostRemovedAlias)(cbr)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Source) > 0 {
		if cbr.Source, err = unmarshalChatBoostSource(aux.Source); err != nil {
			err = fmt.Errorf(errTemplate, "source", err)
			return
		}
	}

	return
}

// UnmarshalJSON Десериализация объекта ExternalReplyInfo с union-полями.
//
//goland:noinspection GoErrorStringFormat
func (ext *ExternalReplyInfo) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "ExternalReplyInfo: не удалось разобрать union-поле %s: %v."
	type externalReplyInfoAlias ExternalReplyInfo
	var (
		aux = struct {
			Origin json.RawMessage `json:"origin"`
			*externalReplyInfoAlias
		}{externalReplyInfoAlias: (*externalReplyInfoAlias)(ext)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Origin) > 0 {
		if ext.Origin, err = unmarshalMessageOrigin(aux.Origin); err != nil {
			err = fmt.Errorf(errTemplate, "origin", err)
			return
		}
	}

	return
}

// UnmarshalJSON Десериализация объекта Message с union-полями.
//
//goland:noinspection GoMixedReceiverTypes,GoErrorStringFormat
func (msg *Message) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "Message: не удалось разобрать union-поле %s: %v."
	type messageAlias Message
	var (
		aux = struct {
			ForwardOrigin json.RawMessage `json:"forward_origin"`
			PinnedMessage json.RawMessage `json:"pinned_message"`
			ReplyMarkup   json.RawMessage `json:"reply_markup"`
			*messageAlias
		}{messageAlias: (*messageAlias)(msg)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.ForwardOrigin) > 0 {
		if msg.ForwardOrigin, err = unmarshalMessageOrigin(aux.ForwardOrigin); err != nil {
			err = fmt.Errorf(errTemplate, "forward_origin", err)
			return
		}
	}
	if len(aux.PinnedMessage) > 0 {
		if msg.PinnedMessage, err = unmarshalMaybeInaccessibleMessage(aux.PinnedMessage); err != nil {
			err = fmt.Errorf(errTemplate, "pinned_message", err)
			return
		}
	}
	if len(aux.ReplyMarkup) > 0 {
		if msg.ReplyMarkup, err = unmarshalReplyMarkup(aux.ReplyMarkup); err != nil {
			err = fmt.Errorf(errTemplate, "reply_markup", err)
			return
		}
	}

	return
}

// UnmarshalJSON Десериализация объекта MessageReactionUpdated с union-полями.
//
//goland:noinspection GoErrorStringFormat
func (mru *MessageReactionUpdated) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "MessageReactionUpdated: не удалось разобрать union-поле %s: %v."
	type messageReactionUpdatedAlias MessageReactionUpdated
	var (
		aux = struct {
			OldReaction []json.RawMessage `json:"old_reaction"`
			NewReaction []json.RawMessage `json:"new_reaction"`
			*messageReactionUpdatedAlias
		}{messageReactionUpdatedAlias: (*messageReactionUpdatedAlias)(mru)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.OldReaction) > 0 {
		mru.OldReaction = make([]ReactionType, 0, len(aux.OldReaction))
		for _, raw := range aux.OldReaction {
			var item ReactionType
			if item, err = unmarshalReactionType(raw); err != nil {
				err = fmt.Errorf(errTemplate, "old_reaction", err)
				return
			}
			mru.OldReaction = append(mru.OldReaction, item)
		}
	}
	if len(aux.NewReaction) > 0 {
		mru.NewReaction = make([]ReactionType, 0, len(aux.NewReaction))
		for _, raw := range aux.NewReaction {
			var item ReactionType
			if item, err = unmarshalReactionType(raw); err != nil {
				err = fmt.Errorf(errTemplate, "new_reaction", err)
				return
			}
			mru.NewReaction = append(mru.NewReaction, item)
		}
	}

	return
}

// UnmarshalJSON Десериализация объекта ReplyParameters с union-полями.
//
//goland:noinspection GoErrorStringFormat
func (rp *ReplyParameters) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "ReplyParameters: не удалось разобрать union-поле %s: %v."
	type replyParametersAlias ReplyParameters
	var (
		aux = struct {
			QuoteRichTexts []json.RawMessage `json:"quote_rich_texts"`
			*replyParametersAlias
		}{replyParametersAlias: (*replyParametersAlias)(rp)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.QuoteRichTexts) > 0 {
		rp.QuoteRichTexts = make([]RichText, 0, len(aux.QuoteRichTexts))
		for _, raw := range aux.QuoteRichTexts {
			var item RichText
			if item, err = unmarshalRichText(raw); err != nil {
				err = fmt.Errorf(errTemplate, "quote_rich_texts", err)
				return
			}
			rp.QuoteRichTexts = append(rp.QuoteRichTexts, item)
		}
	}

	return
}

// UnmarshalJSON Десериализация объекта TextQuote с union-полями.
//
//goland:noinspection GoErrorStringFormat
func (tq *TextQuote) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "TextQuote: не удалось разобрать union-поле %s: %v."
	type textQuoteAlias TextQuote
	var (
		aux = struct {
			RichTexts []json.RawMessage `json:"rich_texts"`
			*textQuoteAlias
		}{textQuoteAlias: (*textQuoteAlias)(tq)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.RichTexts) > 0 {
		tq.RichTexts = make([]RichText, 0, len(aux.RichTexts))
		for _, raw := range aux.RichTexts {
			var item RichText
			if item, err = unmarshalRichText(raw); err != nil {
				err = fmt.Errorf(errTemplate, "rich_texts", err)
				return
			}
			tq.RichTexts = append(tq.RichTexts, item)
		}
	}

	return
}

// Checklist Описывает чек-лист.
type Checklist struct {
	// Title Заголовок контрольного списка.
	Title string `json:"title"`
	// TitleEntities Специальные сущности, которые встречаются в заголовке чек-листа.
	TitleEntities []MessageEntity `json:"title_entities,omitempty"`
	// Tasks Список задач в чек-листе.
	Tasks []ChecklistTask `json:"tasks"`
	// OthersCanAddTasks Истина, если пользователи, кроме создателя списка, могут добавлять задачи в список.
	OthersCanAddTasks bool `json:"others_can_add_tasks,omitempty"`
	// OthersCanMarkTasksAsDone Истина, если пользователи, кроме создателя списка, могут помечать задачи как выполненные или невыполненные.
	OthersCanMarkTasksAsDone bool `json:"others_can_mark_tasks_as_done,omitempty"`
}

// ChecklistTask Описывает задачу в чек-листе.
type ChecklistTask struct {
	// ID Уникальный идентификатор задачи.
	ID int64 `json:"id"`
	// Text Текст задачи.
	Text string `json:"text"`
	// TextEntities Специальные сущности, которые встречаются в тексте задачи.
	TextEntities []MessageEntity `json:"text_entities,omitempty"`
	// CompletedByUser Пользователь, выполнивший задачу; не указывается, если задача не была выполнена пользователем.
	CompletedByUser *User `json:"completed_by_user,omitempty"`
	// CompletedByChat Чат, выполнивший задачу; опускается, если задача не была выполнена чатом.
	CompletedByChat *Chat `json:"completed_by_chat,omitempty"`
	// CompletionDate Момент времени (Unix timestamp), когда задача была выполнена; 0, если задача не была выполнена.
	CompletionDate int64 `json:"completion_date,omitempty"`
}

// ChecklistTasksAdded Описывает служебное сообщение о задачах, добавленных в чек-лист.
type ChecklistTasksAdded struct {
	// ChecklistMessage Сообщение с чек-листом, в который были добавлены задачи. Обратите внимание: объект Message.
	ChecklistMessage *Message `json:"checklist_message,omitempty"`
	// Tasks Список задач, добавленных в чек-лист.
	Tasks []ChecklistTask `json:"tasks"`
}

// ChecklistTasksDone Описывает служебное сообщение о задачах чек-листа, отмеченных выполненными или невыполненными.
type ChecklistTasksDone struct {
	// ChecklistMessage Сообщение с чек-листом, задачи которого были отмечены как выполненные или.
	ChecklistMessage *Message `json:"checklist_message,omitempty"`
	// MarkedAsDoneTaskIDs Идентификаторы задач, отмеченных как выполненные.
	MarkedAsDoneTaskIDs []int64 `json:"marked_as_done_task_ids,omitempty"`
	// MarkedAsNotDoneTaskIDs Идентификаторы задач, отмеченных как невыполненные.
	MarkedAsNotDoneTaskIDs []int64 `json:"marked_as_not_done_task_ids,omitempty"`
}

// InputChecklist Описывает чек-лист для создания.
type InputChecklist struct {
	// Title Заголовок контрольного списка; 1–255 символов после разбора сущностей.
	Title string `json:"title"`
	// ParseMode Режим разбора сущностей в заголовке. Подробнее см. параметры форматирования.
	ParseMode string `json:"parse_mode,omitempty"`
	// TitleEntities Список специальных сущностей в заголовке, которые можно указать вместо parse_mode. В.
	TitleEntities []MessageEntity `json:"title_entities,omitempty"`
	// Tasks Список из 1–30 задач в чек-листе.
	Tasks []InputChecklistTask `json:"tasks"`
	// OthersCanAddTasks Передайте Истина, если другие пользователи могут добавлять задачи в контрольный список.
	OthersCanAddTasks bool `json:"others_can_add_tasks,omitempty"`
	// OthersCanMarkTasksAsDone Передайте Истина, если другие пользователи могут отмечать задачи выполненными или невыполненными в контрольном списке.
	OthersCanMarkTasksAsDone bool `json:"others_can_mark_tasks_as_done,omitempty"`
}

// InputChecklistTask Описывает задачу для добавления в чек-лист.
type InputChecklistTask struct {
	// ID Уникальный идентификатор задачи; должен быть положительным и уникальным среди всех идентификаторов задач, присутствующих в настоящее время в чек-листе.
	ID int64 `json:"id"`
	// Text Текст задачи; 1-100 символов после разбора сущностей.
	Text string `json:"text"`
	// ParseMode Режим разбора сущностей в тексте. Подробнее см. параметры форматирования.
	ParseMode string `json:"parse_mode,omitempty"`
	// TextEntities Список специальных сущностей в тексте, которые можно указать вместо parse_mode. В настоящее.
	TextEntities []MessageEntity `json:"text_entities,omitempty"`
}

// LinkPreviewOptions Описывает параметры, используемые для генерации предпросмотра ссылки.
type LinkPreviewOptions struct {
	// IsDisabled Истина, если предпросмотр ссылки отключён.
	IsDisabled bool `json:"is_disabled,omitempty"`
	// URL URL для предварительного просмотра ссылки. Если пусто, будет использован первый URL, найденный в тексте сообщения.
	URL string `json:"url,omitempty"`
	// PreferSmallMedia Истина, если медиа в предпросмотре ссылки должно быть уменьшено; игнорируется, если URL.
	PreferSmallMedia bool `json:"prefer_small_media,omitempty"`
	// PreferLargeMedia Истина, если медиа в предпросмотре ссылки должно быть увеличено; игнорируется, если URL.
	PreferLargeMedia bool `json:"prefer_large_media,omitempty"`
	// ShowAboveText Истина, если предпросмотр ссылки должен отображаться над текстом сообщения; в противном случае предпросмотр ссылки будет отображаться под текстом сообщения.
	ShowAboveText bool `json:"show_above_text,omitempty"`
}

// SuggestedPostApprovalFailed Описывает служебное сообщение о неудачном одобрении предложенной публикации. В.
type SuggestedPostApprovalFailed struct {
	// SuggestedPostMessage Сообщение с предложенной публикацией, одобрение которой не удалось. Обратите.
	SuggestedPostMessage *Message `json:"suggested_post_message,omitempty"`
	// Price Ожидаемая цена публикации.
	Price SuggestedPostPrice `json:"price"`
}

// SuggestedPostApproved Описывает служебное сообщение об одобрении предложенной публикации.
type SuggestedPostApproved struct {
	// SuggestedPostMessage Сообщение с предложенной публикацией. Обратите внимание: объект Message в этом поле не.
	SuggestedPostMessage *Message `json:"suggested_post_message,omitempty"`
	// Price Сумма, уплаченная за публикацию.
	Price *SuggestedPostPrice `json:"price,omitempty"`
	// SendDate Дата, когда публикация будет опубликована.
	SendDate int64 `json:"send_date"`
}

// SuggestedPostDeclined Описывает служебное сообщение об отклонении предложенной публикации.
type SuggestedPostDeclined struct {
	// SuggestedPostMessage Сообщение с предложенной публикацией. Обратите внимание: объект Message в этом поле не.
	SuggestedPostMessage *Message `json:"suggested_post_message,omitempty"`
	// Comment Комментарий, с которым публикация была отклонена.
	Comment string `json:"comment,omitempty"`
}

// SuggestedPostInfo Содержит информацию о предложенной публикации.
type SuggestedPostInfo struct {
	// State Состояние предложенной публикации. В настоящее время может быть одним из “pending”, “approved”, “declined”.
	State string `json:"state"`
	// Price Предложенная цена публикации. Если поле опущено, публикация бесплатна.
	Price *SuggestedPostPrice `json:"price,omitempty"`
	// SendDate Предложенная дата отправки публикации. Если поле опущено, публикация может быть.
	SendDate int64 `json:"send_date,omitempty"`
}

// SuggestedPostPaid Описывает служебное сообщение об успешной оплате предложенной публикации.
type SuggestedPostPaid struct {
	// SuggestedPostMessage Сообщение с предложенной публикацией. Обратите внимание: объект Message в этом поле не.
	SuggestedPostMessage *Message `json:"suggested_post_message,omitempty"`
	// Currency Валюта, в которой был совершён платёж. В настоящее время одна из “XTR” для Telegram Stars или “TON” для TON.
	Currency string `json:"currency"`
	// Amount Сумма валюты, полученная каналом, в нанограммах; только для платежей в TON граммах.
	Amount int64 `json:"amount,omitempty"`
	// StarAmount Количество Telegram Stars, полученное каналом; только для платежей в Telegram Stars.
	StarAmount *StarAmount `json:"star_amount,omitempty"`
}

// SuggestedPostParameters Содержит параметры публикации, предлагаемой ботом.
type SuggestedPostParameters struct {
	// Price Предложенная цена публикации. Если поле опущено, публикация бесплатна.
	Price *SuggestedPostPrice `json:"price,omitempty"`
	// SendDate Предложенная дата отправки публикации. Если указана, дата должна быть от 300 секунд до.
	SendDate int64 `json:"send_date,omitempty"`
}

// SuggestedPostPrice Описывает цену предлагаемой публикации.
type SuggestedPostPrice struct {
	// Currency Валюта, в которой будет оплачена публикация. В настоящее время должна быть одной из “XTR” для Telegram Stars или “TON” для TON.
	Currency string `json:"currency"`
	// Amount Сумма валюты, которая будет уплачена за публикацию, в наименьших единицах валюты, т.е..
	Amount int64 `json:"amount"`
}

// SuggestedPostRefunded Описывает служебное сообщение о возврате платежа за предложенную публикацию.
type SuggestedPostRefunded struct {
	// SuggestedPostMessage Сообщение с предложенной публикацией. Обратите внимание: объект Message в этом поле не.
	SuggestedPostMessage *Message `json:"suggested_post_message,omitempty"`
	// Reason Причина возврата средств. В настоящее время одно из “post_deleted”, если публикация была.
	Reason string `json:"reason"`
}
