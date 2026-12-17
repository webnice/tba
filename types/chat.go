package types

import (
	"encoding/json"
	"fmt"
)

// User Этот объект представляет пользователя или бота Telegram.
type User struct {
	// ID Уникальный идентификатор этого пользователя или бота.
	ID int64 `json:"id"`
	// IsBot Истина, если этот пользователь является ботом.
	IsBot bool `json:"is_bot"`
	// FirstName Имя пользователя или бота.
	FirstName string `json:"first_name"`
	// LastName Фамилия пользователя или бота.
	LastName string `json:"last_name,omitempty"`
	// Username Юзернейм пользователя или бота.
	Username string `json:"username,omitempty"`
	// LanguageCode Языковой тег IETF языка пользователя.
	LanguageCode string `json:"language_code,omitempty"`
	// IsPremium Истина, если этот пользователь является пользователем Telegram Premium.
	IsPremium bool `json:"is_premium,omitempty"`
	// AddedToAttachmentMenu Истина, если этот пользователь добавил бота в меню вложений.
	AddedToAttachmentMenu bool `json:"added_to_attachment_menu,omitempty"`
}

// Chat Этот объект представляет чат.
type Chat struct {
	// ID Уникальный идентификатор этого чата.
	ID int64 `json:"id"`
	// Type Тип чата, может быть “private”, “group”, “supergroup” или “channel”.
	Type string `json:"type"`
	// Title Название для супергрупп, каналов и групповых чатов.
	Title string `json:"title,omitempty"`
	// Username Юзернейм для личных чатов, супергрупп и каналов, если доступен.
	Username string `json:"username,omitempty"`
	// FirstName Имя собеседника в личном чате.
	FirstName string `json:"first_name,omitempty"`
	// LastName Фамилия собеседника в личном чате.
	LastName string `json:"last_name,omitempty"`
	// IsForum Истина, если супергруппа является форумом (включены темы).
	IsForum bool `json:"is_forum,omitempty"`
	// IsDirectMessages Истина, если чат является чатом прямых сообщений канала.
	IsDirectMessages bool `json:"is_direct_messages,omitempty"`
}

// ChatFullInfo Этот объект содержит полную информацию о чате.
type ChatFullInfo struct {
	// ID Уникальный идентификатор этого чата.
	ID int64 `json:"id"`
	// Type Тип чата, может быть “private”, “group”, “supergroup” или “channel”.
	Type string `json:"type"`
	// Title Название для супергрупп, каналов и групповых чатов.
	Title string `json:"title,omitempty"`
	// Username Юзернейм для личных чатов, супергрупп и каналов, если доступен.
	Username string `json:"username,omitempty"`
	// FirstName Имя собеседника в личном чате.
	FirstName string `json:"first_name,omitempty"`
	// LastName Фамилия собеседника в личном чате.
	LastName string `json:"last_name,omitempty"`
	// IsForum Истина, если супергруппа является форумом (включены темы).
	IsForum bool `json:"is_forum,omitempty"`
	// IsDirectMessages Истина, если чат является чатом прямых сообщений канала.
	IsDirectMessages bool `json:"is_direct_messages,omitempty"`
	// AccentColorID Идентификатор акцентного цвета для названия чата и фонов фотографии чата, заголовка ответа и предпросмотра ссылки. Подробнее см. акцентные цвета.
	AccentColorID int64 `json:"accent_color_id"`
	// MaxReactionCount Максимальное число реакций, которые можно установить на сообщение в чате.
	MaxReactionCount int64 `json:"max_reaction_count"`
	// Photo Фотография чата.
	Photo *ChatPhoto `json:"photo,omitempty"`
	// ActiveUsernames Если не пуст, список всех активных имён пользователей чата ; для личных чатов, супергрупп и каналов.
	ActiveUsernames []string `json:"active_usernames,omitempty"`
	// Birthdate Для личных чатов — дата рождения пользователя.
	Birthdate *Birthdate `json:"birthdate,omitempty"`
	// BusinessIntro Для личных чатов с бизнес-аккаунтами — представление бизнеса.
	BusinessIntro *BusinessIntro `json:"business_intro,omitempty"`
	// BusinessLocation Для личных чатов с бизнес-аккаунтами — местоположение бизнеса.
	BusinessLocation *BusinessLocation `json:"business_location,omitempty"`
	// BusinessOpeningHours Для личных чатов с бизнес-аккаунтами — часы работы бизнеса.
	BusinessOpeningHours *BusinessOpeningHours `json:"business_opening_hours,omitempty"`
	// PersonalChat Для личных чатов — личный канал пользователя.
	PersonalChat *Chat `json:"personal_chat,omitempty"`
	// ParentChat Информация о соответствующем чате канала; только для чатов прямых сообщений.
	ParentChat *Chat `json:"parent_chat,omitempty"`
	// AvailableReactions Список доступных реакций, разрешённых в чате. Если не указан, разрешены все эмодзи-реакции.
	AvailableReactions []ReactionType `json:"available_reactions,omitempty"`
	// BackgroundCustomEmojiID Идентификатор пользовательского эмодзи, выбранного чатом для фона заголовка ответа и предпросмотра ссылки.
	BackgroundCustomEmojiID string `json:"background_custom_emoji_id,omitempty"`
	// ProfileAccentColorID Идентификатор акцентного цвета для фона профиля чата. Подробнее см. акцентные цвета профиля.
	ProfileAccentColorID int64 `json:"profile_accent_color_id,omitempty"`
	// ProfileBackgroundCustomEmojiID Идентификатор пользовательского эмодзи, выбранного чатом для фона профиля.
	ProfileBackgroundCustomEmojiID string `json:"profile_background_custom_emoji_id,omitempty"`
	// EmojiStatusCustomEmojiID Идентификатор пользовательского эмодзи статуса чата или собеседника в личном чате.
	EmojiStatusCustomEmojiID string `json:"emoji_status_custom_emoji_id,omitempty"`
	// EmojiStatusExpirationDate Дата истечения срока действия статуса-эмодзи чата или собеседника в личном чате, в Unix-времени, если есть.
	EmojiStatusExpirationDate int64 `json:"emoji_status_expiration_date,omitempty"`
	// Bio Биография собеседника в личном чате.
	Bio string `json:"bio,omitempty"`
	// HasPrivateForwards Истина, если настройки конфиденциальности собеседника в личном чате разрешают использовать ссылки `tg://user?id=<user_id> ` только в чатах с пользователем.
	HasPrivateForwards bool `json:"has_private_forwards,omitempty"`
	// HasRestrictedVoiceAndVideoMessages Истина, если настройки конфиденциальности собеседника ограничивают отправку голосовых сообщений и видеозаметок в личном чате.
	HasRestrictedVoiceAndVideoMessages bool `json:"has_restricted_voice_and_video_messages,omitempty"`
	// JoinToSendMessages Истина, если пользователи должны вступить в супергруппу, прежде чем смогут отправлять сообщения.
	JoinToSendMessages bool `json:"join_to_send_messages,omitempty"`
	// JoinByRequest Если все пользователи, напрямую вступающие в супергруппу без использования ссылки-приглашения, должны быть одобрены администраторами супергруппы.
	JoinByRequest bool `json:"join_by_request,omitempty"`
	// Description Описание для групп, супергрупп и чатов каналов.
	Description string `json:"description,omitempty"`
	// InviteLink Основная ссылка-приглашение для групп, супергрупп и чатов каналов.
	InviteLink string `json:"invite_link,omitempty"`
	// PinnedMessage Самое последнее закреплённое сообщение (по дате отправки).
	PinnedMessage *Message `json:"pinned_message,omitempty"`
	// Permissions Стандартные права участника чата для групп и супергрупп.
	Permissions *ChatPermissions `json:"permissions,omitempty"`
	// AcceptedGiftTypes Информация о типах подарков, принимаемых чатом или соответствующим пользователем в личных чатах.
	AcceptedGiftTypes AcceptedGiftTypes `json:"accepted_gift_types"`
	// CanSendPaidMedia Если в чат канала можно отправлять или пересылать сообщения с платными медиафайлами. Поле доступно только для чатов каналов.
	CanSendPaidMedia bool `json:"can_send_paid_media,omitempty"`
	// SlowModeDelay Для супергрупп — минимально допустимая задержка между последовательными сообщениями, отправляемыми каждым пользователем без привилегий; в секундах.
	SlowModeDelay int64 `json:"slow_mode_delay,omitempty"`
	// UnrestrictBoostCount Для супергрупп — минимальное количество бустов, которое пользователь без прав администратора должен добавить, чтобы игнорировать медленный режим и права чата.
	UnrestrictBoostCount int64 `json:"unrestrict_boost_count,omitempty"`
	// MessageAutoDeleteTime Время, по истечении которого все сообщения, отправленные в чат, будут автоматически удалены; в секундах.
	MessageAutoDeleteTime int64 `json:"message_auto_delete_time,omitempty"`
	// HasAggressiveAntiSpamEnabled Если в супергруппе включена усиленная антиспам-проверка. Поле доступно только администраторам чата.
	HasAggressiveAntiSpamEnabled bool `json:"has_aggressive_anti_spam_enabled,omitempty"`
	// HasHiddenMembers Если не-администраторы могут получить только список ботов и администраторов в чате.
	HasHiddenMembers bool `json:"has_hidden_members,omitempty"`
	// HasProtectedContent Если сообщения из чата нельзя пересылать в другие чаты.
	HasProtectedContent bool `json:"has_protected_content,omitempty"`
	// HasVisibleHistory Если новые участники чата будут иметь доступ к старым сообщениям; доступно только администраторам чата.
	HasVisibleHistory bool `json:"has_visible_history,omitempty"`
	// StickerSetName Для супергрупп — название набора стикеров группы.
	StickerSetName string `json:"sticker_set_name,omitempty"`
	// CanSetStickerSet Если бот может изменять набор стикеров группы.
	CanSetStickerSet bool `json:"can_set_sticker_set,omitempty"`
	// CustomEmojiStickerSetName Для супергрупп — название набора кастомных эмодзи-стикеров группы. Кастомные эмодзи из этого набора могут использовать все пользователи и боты в группе.
	CustomEmojiStickerSetName string `json:"custom_emoji_sticker_set_name,omitempty"`
	// LinkedChatID Уникальный идентификатор связанного чата, т.е. идентификатор группы обсуждения для канала и наоборот; для супергрупп и чатов каналов.
	LinkedChatID int64 `json:"linked_chat_id,omitempty"`
	// Location Для супергрупп — местоположение, к которому подключена супергруппа.
	Location *ChatLocation `json:"location,omitempty"`
	// Rating Для личных чатов — рейтинг пользователя, если есть.
	Rating *UserRating `json:"rating,omitempty"`
	// FirstProfileAudio Для личных чатов — первое аудио, добавленное в профиль пользователя.
	FirstProfileAudio *Audio `json:"first_profile_audio,omitempty"`
	// UniqueGiftColors Цветовая схема на основе уникального подарка, которая должна использоваться для имени чата, ответов на сообщения и предпросмотра ссылок.
	UniqueGiftColors *UniqueGiftColors `json:"unique_gift_colors,omitempty"`
	// PaidMessageStarCount Число Telegram Stars, которое обычный пользователь должен заплатить, чтобы отправить сообщение в чат.
	PaidMessageStarCount int64 `json:"paid_message_star_count,omitempty"`
	// GuardBot Бот, обрабатывающий запросы на вступление в чат. Поле доступно только администраторам чата.
	GuardBot *User `json:"guard_bot,omitempty"`
	// Community Сообщество, к которому принадлежит чат.
	Community *Community `json:"community,omitempty"`
	// TonWalletCard Для личных чатов — карточка кошелька TON пользователя, отображаемая на странице его профиля.
	TonWalletCard *TonWalletCard `json:"ton_wallet_card,omitempty"`
	// ShareTheme Для личных чатов, супергрупп и каналов — тема экрана для совместного использования ссылки на пользователя или чат;
	ShareTheme ChatShareTheme `json:"share_theme,omitempty"`
}

// UnmarshalJSON Десериализация объекта ChatFullInfo с union-полями.
//
//goland:noinspection GoErrorStringFormat
func (cf *ChatFullInfo) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "ChatFullInfo: не удалось разобрать union-поле %s: %v."
	type chatFullInfoAlias ChatFullInfo
	var (
		aux = struct {
			ShareTheme         json.RawMessage   `json:"share_theme,omitempty"`
			AvailableReactions []json.RawMessage `json:"available_reactions,omitempty"`
			*chatFullInfoAlias
		}{chatFullInfoAlias: (*chatFullInfoAlias)(cf)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.ShareTheme) > 0 {
		if cf.ShareTheme, err = unmarshalChatShareTheme(aux.ShareTheme); err != nil {
			err = fmt.Errorf(errTemplate, "share_theme", err)
			return
		}
	}
	if len(aux.AvailableReactions) > 0 {
		cf.AvailableReactions = make([]ReactionType, 0, len(aux.AvailableReactions))
		for _, raw := range aux.AvailableReactions {
			var item ReactionType
			if item, err = unmarshalReactionType(raw); err != nil {
				err = fmt.Errorf(errTemplate, "available_reactions", err)
				return
			}
			cf.AvailableReactions = append(cf.AvailableReactions, item)
		}
	}
	return
}

// ChatBackground Этот объект представляет фон чата.
type ChatBackground struct {
	// Type Тип фона.
	Type BackgroundType `json:"type"`
}

// UnmarshalJSON Десериализация объекта ChatBackground с union-полями.
//
//goland:noinspection DuplicatedCode,GoErrorStringFormat
func (cb *ChatBackground) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "ChatBackground: не удалось разобрать union-поле %s: %v."
	type chatBackgroundAlias ChatBackground
	var (
		aux = struct {
			Type json.RawMessage `json:"type"`
			*chatBackgroundAlias
		}{chatBackgroundAlias: (*chatBackgroundAlias)(cb)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Type) > 0 {
		if cb.Type, err = unmarshalBackgroundType(aux.Type); err != nil {
			err = fmt.Errorf(errTemplate, "type", err)
			return
		}
	}
	return
}

// UsersShared Этот объект содержит информацию о пользователях, чьи идентификаторы были отправлены боту с помощью кнопки KeyboardButtonRequestUsers.
type UsersShared struct {
	// RequestID Идентификатор запроса.
	RequestID int64 `json:"request_id"`
	// Users Информация о пользователях, которыми поделились с ботом.
	Users []SharedUser `json:"users"`
}

// UserProfilePhotos Этот объект представляет фотографии профиля пользователя.
type UserProfilePhotos struct {
	// TotalCount Общее количество фотографий профиля целевого пользователя.
	TotalCount int64 `json:"total_count"`
	// Photos Запрошенные фотографии профиля (в до 4 размерах каждая).
	Photos [][]PhotoSize `json:"photos"`
}

// UserProfileAudios Этот объект представляет аудиофайлы, отображаемые в профиле пользователя.
type UserProfileAudios struct {
	// TotalCount Общее количество аудиофайлов профиля целевого пользователя.
	TotalCount int64 `json:"total_count"`
	// Audios Запрошенные аудиозаписи профиля.
	Audios []Audio `json:"audios"`
}

// ChatPhoto Этот объект представляет фото чата.
type ChatPhoto struct {
	// SmallFileID Идентификатор файла малого фото чата (160x160). Этот file_id можно использовать только для загрузки фото и только пока фото не изменено.
	SmallFileID string `json:"small_file_id"`
	// SmallFileUniqueID Уникальный идентификатор файла малого (160x160) фото чата, который должен оставаться одинаковым со временем и для разных ботов.
	SmallFileUniqueID string `json:"small_file_unique_id"`
	// BigFileID Идентификатор файла большого фото чата (640x640). Этот file_id можно использовать только для загрузки фото и только пока фото не изменено.
	BigFileID string `json:"big_file_id"`
	// BigFileUniqueID Уникальный идентификатор файла большого (640x640) фото чата, который должен оставаться одинаковым со временем и для разных ботов.
	BigFileUniqueID string `json:"big_file_unique_id"`
}

// ChatInviteLink Представляет ссылку-приглашение для чата.
type ChatInviteLink struct {
	// InviteLink Ссылка-приглашение. Если ссылка была создана другим администратором чата, вторая часть ссылки будет заменена на “…”.
	InviteLink string `json:"invite_link"`
	// Creator Создатель ссылки.
	Creator User `json:"creator"`
	// CreatesJoinRequest Истина, если пользователи, вступающие в чат по ссылке, должны быть одобрены администраторами чата.
	CreatesJoinRequest bool `json:"creates_join_request"`
	// IsPrimary Истина, если ссылка является основной.
	IsPrimary bool `json:"is_primary"`
	// IsRevoked Истина, если ссылка отозвана.
	IsRevoked bool `json:"is_revoked"`
	// Name Название ссылки-приглашения.
	Name string `json:"name,omitempty"`
	// ExpireDate Момент времени (Unix timestamp), когда ссылка истечёт или уже истекла.
	ExpireDate Time `json:"expire_date,omitempty"`
	// MemberLimit Максимальное число пользователей, которые могут одновременно состоять в чате после вступления по этой ссылке-приглашению; 1-99999.
	MemberLimit int64 `json:"member_limit,omitempty"`
	// PendingJoinRequestCount Количество ожидающих запросов на вступление, созданных по этой ссылке.
	PendingJoinRequestCount int64 `json:"pending_join_request_count,omitempty"`
	// SubscriptionPeriod Число секунд, в течение которых подписка будет активна до следующего платежа.
	SubscriptionPeriod int64 `json:"subscription_period,omitempty"`
	// SubscriptionPrice Количество Telegram Stars, которое пользователь должен платить изначально и после каждого последующего периода подписки, чтобы состоять в чате по ссылке.
	SubscriptionPrice int64 `json:"subscription_price,omitempty"`
}

// ChatAdministratorRights Представляет права администратора в чате.
type ChatAdministratorRights struct {
	// IsAnonymous Истина, если присутствие пользователя в чате скрыто.
	IsAnonymous bool `json:"is_anonymous"`
	// CanManageChat Если администратор может получить доступ к журналу событий чата, получить список бустов, видеть скрытых участников супергруппы и канала, сообщать о.
	CanManageChat bool `json:"can_manage_chat"`
	// CanDeleteMessages Если администратор может удалять сообщения других пользователей.
	CanDeleteMessages bool `json:"can_delete_messages"`
	// CanManageVideoChats Если администратор может управлять видеочатами.
	CanManageVideoChats bool `json:"can_manage_video_chats"`
	// CanRestrictMembers Если администратор может ограничивать, блокировать или разблокировать участников чата или получать доступ к статистике супергруппы.
	CanRestrictMembers bool `json:"can_restrict_members"`
	// CanPromoteMembers Если администратор может добавлять новых администраторов с подмножеством своих прав или понижать администраторов, которых он назначил напрямую или косвенно.
	CanPromoteMembers bool `json:"can_promote_members"`
	// CanChangeInfo Истина, если пользователю разрешено изменять название чата, фото и другие настройки.
	CanChangeInfo bool `json:"can_change_info"`
	// CanInviteUsers Истина, если пользователю разрешено приглашать новых пользователей в чат.
	CanInviteUsers bool `json:"can_invite_users"`
	// CanPostStories Если администратор может публиковать истории в чате.
	CanPostStories bool `json:"can_post_stories"`
	// CanEditStories Если администратор может редактировать истории, опубликованные другими пользователями, публиковать истории на странице чата, закреплять истории чата и получать.
	CanEditStories bool `json:"can_edit_stories"`
	// CanDeleteStories Если администратор может удалять истории, опубликованные другими пользователями.
	CanDeleteStories bool `json:"can_delete_stories"`
	// CanPostMessages Если администратор может публиковать сообщения в канале, одобрять предложенные публикации или получать доступ к статистике канала; только для каналов.
	CanPostMessages bool `json:"can_post_messages,omitempty"`
	// CanEditMessages Если администратор может редактировать сообщения других пользователей и закреплять сообщения; только для каналов.
	CanEditMessages bool `json:"can_edit_messages,omitempty"`
	// CanPinMessages Истина, если пользователю разрешено закреплять сообщения; только для групп и супергрупп.
	CanPinMessages bool `json:"can_pin_messages,omitempty"`
	// CanManageTopics Истина, если пользователю разрешено создавать, переименовывать, закрывать и повторно открывать темы форума; только для супергрупп.
	CanManageTopics bool `json:"can_manage_topics,omitempty"`
	// CanManageDirectMessages Если администратор может управлять прямыми сообщениями канала и отклонять предложенные публикации; только для каналов.
	CanManageDirectMessages bool `json:"can_manage_direct_messages,omitempty"`
	// CanManageTags Если администратор может редактировать теги обычных участников; только для групп и супергрупп.
	CanManageTags bool `json:"can_manage_tags,omitempty"`
	// CanSendWelcomeMessages Если администратор может управлять приветственными сообщениями чата или напрямую отправлять их в случае ботов.
	CanSendWelcomeMessages bool `json:"can_send_welcome_messages"`
}

// ChatMemberUpdated Этот объект представляет изменения статуса участника чата.
type ChatMemberUpdated struct {
	// Chat Чат, участником которого является пользователь.
	Chat Chat `json:"chat"`
	// From Исполнитель действия, которое привело к изменению.
	From User `json:"from"`
	// Date Дата внесения изменения в формате Unix-времени.
	Date Time `json:"date"`
	// OldChatMember Предыдущая информация об участнике чата.
	OldChatMember ChatMember `json:"old_chat_member"`
	// NewChatMember Новая информация об участнике чата.
	NewChatMember ChatMember `json:"new_chat_member"`
	// InviteLink Ссылка-приглашение в чат, использованная пользователем для вступления в чат; только для событий вступления по ссылке-приглашению.
	InviteLink *ChatInviteLink `json:"invite_link,omitempty"`
	// ViaJoinRequest Истина, если пользователь вступил в чат после отправки прямого запроса на вступление без использования ссылки-приглашения и был одобрен администратором.
	ViaJoinRequest bool `json:"via_join_request,omitempty"`
	// ViaChatFolderInviteLink Истина, если пользователь вступил в чат по ссылке-приглашению папки чатов.
	ViaChatFolderInviteLink bool `json:"via_chat_folder_invite_link,omitempty"`
}

// UnmarshalJSON Десериализация объекта ChatMemberUpdated с union-полями.
//
//goland:noinspection GoErrorStringFormat
func (cmu *ChatMemberUpdated) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "ChatMemberUpdated: не удалось разобрать union-поле %s: %v."
	type chatMemberUpdatedAlias ChatMemberUpdated
	var (
		aux = struct {
			OldChatMember json.RawMessage `json:"old_chat_member"`
			NewChatMember json.RawMessage `json:"new_chat_member"`
			*chatMemberUpdatedAlias
		}{chatMemberUpdatedAlias: (*chatMemberUpdatedAlias)(cmu)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.OldChatMember) > 0 {
		if cmu.OldChatMember, err = unmarshalChatMember(aux.OldChatMember); err != nil {
			err = fmt.Errorf(errTemplate, "old_chat_member", err)
			return
		}
	}
	if len(aux.NewChatMember) > 0 {
		if cmu.NewChatMember, err = unmarshalChatMember(aux.NewChatMember); err != nil {
			err = fmt.Errorf(errTemplate, "new_chat_member", err)
			return
		}
	}
	return
}

// ChatMemberOwner Представляет участника чата, который владеет чатом и имеет все привилегии администратора.
type ChatMemberOwner struct {
	// Status Статус участника в чате, всегда “creator”.
	Status string `json:"status"`
	// User Информация о пользователе.
	User User `json:"user"`
	// IsAnonymous Истина, если присутствие пользователя в чате скрыто.
	IsAnonymous bool `json:"is_anonymous"`
	// CustomTitle Пользовательский заголовок для этого пользователя.
	CustomTitle string `json:"custom_title,omitempty"`
}

// ChatMemberAdministrator Представляет участника чата с некоторыми дополнительными привилегиями.
type ChatMemberAdministrator struct {
	// Status Статус участника в чате, всегда “administrator”.
	Status string `json:"status"`
	// User Информация о пользователе.
	User User `json:"user"`
	// CanBeEdited Истина, если боту разрешено редактировать права администратора этого пользователя.
	CanBeEdited bool `json:"can_be_edited"`
	// IsAnonymous Истина, если присутствие пользователя в чате скрыто.
	IsAnonymous bool `json:"is_anonymous"`
	// CanManageChat Если администратор может получить доступ к журналу событий чата, получить список бустов, видеть скрытых участников супергруппы и канала, сообщать о.
	CanManageChat bool `json:"can_manage_chat"`
	// CanDeleteMessages Если администратор может удалять сообщения других пользователей.
	CanDeleteMessages bool `json:"can_delete_messages"`
	// CanManageVideoChats Если администратор может управлять видеочатами.
	CanManageVideoChats bool `json:"can_manage_video_chats"`
	// CanRestrictMembers Если администратор может ограничивать, блокировать или разблокировать участников чата или получать доступ к статистике супергруппы.
	CanRestrictMembers bool `json:"can_restrict_members"`
	// CanPromoteMembers Если администратор может добавлять новых администраторов с подмножеством своих прав или понижать администраторов, которых он назначил напрямую или косвенно.
	CanPromoteMembers bool `json:"can_promote_members"`
	// CanChangeInfo Истина, если пользователю разрешено изменять название чата, фото и другие настройки.
	CanChangeInfo bool `json:"can_change_info"`
	// CanInviteUsers Истина, если пользователю разрешено приглашать новых пользователей в чат.
	CanInviteUsers bool `json:"can_invite_users"`
	// CanPostStories Если администратор может публиковать истории в чате.
	CanPostStories bool `json:"can_post_stories"`
	// CanEditStories Если администратор может редактировать истории, опубликованные другими пользователями, публиковать истории на странице чата, закреплять истории чата и получать.
	CanEditStories bool `json:"can_edit_stories"`
	// CanDeleteStories Если администратор может удалять истории, опубликованные другими пользователями.
	CanDeleteStories bool `json:"can_delete_stories"`
	// CanPostMessages Если администратор может публиковать сообщения в канале, одобрять предложенные публикации или получать доступ к статистике канала; только для каналов.
	CanPostMessages bool `json:"can_post_messages,omitempty"`
	// CanEditMessages Если администратор может редактировать сообщения других пользователей и закреплять сообщения; только для каналов.
	CanEditMessages bool `json:"can_edit_messages,omitempty"`
	// CanPinMessages Истина, если пользователю разрешено закреплять сообщения; только для групп и супергрупп.
	CanPinMessages bool `json:"can_pin_messages,omitempty"`
	// CanManageTopics Истина, если пользователю разрешено создавать, переименовывать, закрывать и повторно открывать темы форума; только для супергрупп.
	CanManageTopics bool `json:"can_manage_topics,omitempty"`
	// CanManageDirectMessages Если администратор может управлять прямыми сообщениями канала и отклонять предложенные публикации; только для каналов.
	CanManageDirectMessages bool `json:"can_manage_direct_messages,omitempty"`
	// CanManageTags Если администратор может редактировать теги обычных участников; только для групп и супергрупп.
	CanManageTags bool `json:"can_manage_tags,omitempty"`
	// CanSendWelcomeMessages Если администратор может управлять приветственными сообщениями чата или напрямую отправлять их в случае ботов.
	CanSendWelcomeMessages bool `json:"can_send_welcome_messages"`
	// CustomTitle Пользовательский заголовок для этого пользователя.
	CustomTitle string `json:"custom_title,omitempty"`
}

// ChatMemberMember Представляет участника чата без дополнительных привилегий или ограничений.
type ChatMemberMember struct {
	// Status Статус участника в чате, всегда “member”.
	Status string `json:"status"`
	// Tag Тег участника.
	Tag string `json:"tag,omitempty"`
	// User Информация о пользователе.
	User User `json:"user"`
	// UntilDate Дата истечения подписки пользователя; Unix-время.
	UntilDate Time `json:"until_date,omitempty"`
}

// ChatMemberRestricted Представляет участника чата, находящегося под определёнными ограничениями в чате. Только супергруппы.
type ChatMemberRestricted struct {
	// Status Статус участника в чате, всегда “restricted”.
	Status string `json:"status"`
	// Tag Тег участника.
	Tag string `json:"tag,omitempty"`
	// User Информация о пользователе.
	User User `json:"user"`
	// IsMember Истина, если пользователь является участником чата в момент запроса.
	IsMember bool `json:"is_member"`
	// CanSendMessages Истина, если пользователю разрешено отправлять текстовые сообщения, расширенные сообщения, контакты, розыгрыши, победителей розыгрышей, счета, геопозиции и.
	CanSendMessages bool `json:"can_send_messages"`
	// CanSendAudios Истина, если пользователю разрешено отправлять аудио.
	CanSendAudios bool `json:"can_send_audios"`
	// CanSendDocuments Истина, если пользователю разрешено отправлять документы.
	CanSendDocuments bool `json:"can_send_documents"`
	// CanSendPhotos Истина, если пользователю разрешено отправлять фото.
	CanSendPhotos bool `json:"can_send_photos"`
	// CanSendVideos Истина, если пользователю разрешено отправлять видео.
	CanSendVideos bool `json:"can_send_videos"`
	// CanSendVideoNotes Истина, если пользователю разрешено отправлять видеозаметки.
	CanSendVideoNotes bool `json:"can_send_video_notes"`
	// CanSendVoiceNotes Истина, если пользователю разрешено отправлять голосовые сообщения.
	CanSendVoiceNotes bool `json:"can_send_voice_notes"`
	// CanSendPolls Истина, если пользователю разрешено отправлять опросы и чеклисты.
	CanSendPolls bool `json:"can_send_polls"`
	// CanSendOtherMessages Истина, если пользователю разрешено отправлять анимации, игры, стикеры, виджеты и использовать встроенных ботов.
	CanSendOtherMessages bool `json:"can_send_other_messages"`
	// CanAddWebPagePreviews Истина, если пользователю разрешено добавлять предпросмотры веб-страниц к своим сообщениям.
	CanAddWebPagePreviews bool `json:"can_add_web_page_previews"`
	// CanReactToMessages Истина, если пользователю разрешено реагировать на сообщения.
	CanReactToMessages bool `json:"can_react_to_messages"`
	// CanEditTag Истина, если пользователю разрешено редактировать свой тег.
	CanEditTag bool `json:"can_edit_tag"`
	// CanChangeInfo Истина, если пользователю разрешено изменять название чата, фото и другие настройки.
	CanChangeInfo bool `json:"can_change_info"`
	// CanInviteUsers Истина, если пользователю разрешено приглашать новых пользователей в чат.
	CanInviteUsers bool `json:"can_invite_users"`
	// CanPinMessages Истина, если пользователю разрешено закреплять сообщения.
	CanPinMessages bool `json:"can_pin_messages"`
	// CanManageTopics Истина, если пользователю разрешено создавать темы форума.
	CanManageTopics bool `json:"can_manage_topics"`
	// UntilDate Дата снятия ограничений для этого пользователя; Unix-время. Если 0, пользователь ограничен навсегда.
	UntilDate Time `json:"until_date"`
}

// ChatMemberLeft Представляет участника чата, который в настоящее время не является участником чата, но может присоединиться к нему самостоятельно.
type ChatMemberLeft struct {
	// Status Статус участника в чате, всегда “left”.
	Status string `json:"status"`
	// User Информация о пользователе.
	User User `json:"user"`
}

// ChatMemberBanned Представляет участника чата, который был забанен в чате и не может вернуться в чат или просматривать сообщения чата.
type ChatMemberBanned struct {
	// Status Статус участника в чате, всегда “kicked”.
	Status string `json:"status"`
	// User Информация о пользователе.
	User User `json:"user"`
	// UntilDate Дата снятия ограничений для этого пользователя; Unix-время. Если 0, пользователь забанен навсегда.
	UntilDate Time `json:"until_date"`
}

// ChatJoinRequest Представляет запрос на присоединение, отправленный в чат.
type ChatJoinRequest struct {
	// Chat Чат, в который был отправлен запрос.
	Chat Chat `json:"chat"`
	// From Пользователь, отправивший заявку на присоединение.
	From User `json:"from"`
	// UserChatID Идентификатор личного чата с пользователем, отправившим запрос на вступление.
	UserChatID int64 `json:"user_chat_id"`
	// Date Дата отправки запроса в формате Unix-времени.
	Date Time `json:"date"`
	// Bio Биография пользователя.
	Bio string `json:"bio,omitempty"`
	// InviteLink Ссылка-приглашение в чат, использованная пользователем для отправки запроса на вступление.
	InviteLink *ChatInviteLink `json:"invite_link,omitempty"`
	// QueryID Идентификатор запроса на вступление; только для ботов, назначенных обрабатывать запросы на вступление.
	QueryID string `json:"query_id,omitempty"`
}

// ChatPermissions Описывает действия, которые пользователь без прав администратора может выполнять в чате.
type ChatPermissions struct {
	// CanSendMessages Истина, если пользователю разрешено отправлять текстовые сообщения, расширенные сообщения, контакты, розыгрыши, победителей розыгрышей, счета, геопозиции и.
	CanSendMessages bool `json:"can_send_messages,omitempty"`
	// CanSendAudios Истина, если пользователю разрешено отправлять аудио.
	CanSendAudios bool `json:"can_send_audios,omitempty"`
	// CanSendDocuments Истина, если пользователю разрешено отправлять документы.
	CanSendDocuments bool `json:"can_send_documents,omitempty"`
	// CanSendPhotos Истина, если пользователю разрешено отправлять фото.
	CanSendPhotos bool `json:"can_send_photos,omitempty"`
	// CanSendVideos Истина, если пользователю разрешено отправлять видео.
	CanSendVideos bool `json:"can_send_videos,omitempty"`
	// CanSendVideoNotes Истина, если пользователю разрешено отправлять видеозаметки.
	CanSendVideoNotes bool `json:"can_send_video_notes,omitempty"`
	// CanSendVoiceNotes Истина, если пользователю разрешено отправлять голосовые сообщения.
	CanSendVoiceNotes bool `json:"can_send_voice_notes,omitempty"`
	// CanSendPolls Истина, если пользователю разрешено отправлять опросы и чеклисты.
	CanSendPolls bool `json:"can_send_polls,omitempty"`
	// CanSendOtherMessages Истина, если пользователю разрешено отправлять анимации, игры, стикеры, виджеты и использовать встроенных ботов.
	CanSendOtherMessages bool `json:"can_send_other_messages,omitempty"`
	// CanAddWebPagePreviews Истина, если пользователю разрешено добавлять предпросмотры веб-страниц к своим сообщениям.
	CanAddWebPagePreviews bool `json:"can_add_web_page_previews,omitempty"`
	// CanReactToMessages Истина, если пользователю разрешено реагировать на сообщения. Если не указано, по умолчанию равно значению can_send_messages .
	CanReactToMessages bool `json:"can_react_to_messages,omitempty"`
	// CanEditTag Истина, если пользователю разрешено редактировать свой тег. Если не указано, по умолчанию равно значению can_pin_messages .
	CanEditTag bool `json:"can_edit_tag,omitempty"`
	// CanChangeInfo Истина, если пользователю разрешено изменять название чата, фото и другие настройки. Игнорируется в публичных супергруппах.
	CanChangeInfo bool `json:"can_change_info,omitempty"`
	// CanInviteUsers Истина, если пользователю разрешено приглашать новых пользователей в чат.
	CanInviteUsers bool `json:"can_invite_users,omitempty"`
	// CanPinMessages Истина, если пользователю разрешено закреплять сообщения. Игнорируется в публичных супергруппах.
	CanPinMessages bool `json:"can_pin_messages,omitempty"`
	// CanManageTopics Истина, если пользователю разрешено создавать темы форума. Если не указано, по умолчанию равно значению can_pin_messages.
	CanManageTopics bool `json:"can_manage_topics,omitempty"`
}

// UserRating Этот объект описывает рейтинг пользователя на основе его расходов в Telegram Stars.
type UserRating struct {
	// Level Текущий уровень пользователя, указывающий на его надёжность при покупке цифровых товаров и услуг.
	Level int64 `json:"level"`
	// Rating Числовое значение рейтинга пользователя; чем выше рейтинг, тем лучше.
	Rating int64 `json:"rating"`
	// CurrentLevelRating Значение рейтинга, необходимое для текущего уровня.
	CurrentLevelRating int64 `json:"current_level_rating"`
	// NextLevelRating Значение рейтинга, необходимое для следующего уровня; пропускается, если достигнут максимальный уровень.
	NextLevelRating int64 `json:"next_level_rating,omitempty"`
}

// ChatShareThemeEmoji Тема с эмодзи на фоне.
type ChatShareThemeEmoji struct {
	// Type Тип темы, всегда “emoji”.
	Type string `json:"type"`
	// Emojis Эмодзи; 0-6 обычных или пользовательских эмодзи.
	Emojis []EmojiType `json:"emojis"`
	// BackgroundBackdropID Идентификатор фона, используемого в качестве заднего плана; не указывается, если используется фон по умолчанию.
	BackgroundBackdropID int64 `json:"background_backdrop_id,omitempty"`
}

// UnmarshalJSON Десериализация объекта ChatShareThemeEmoji с union-полями.
//
//goland:noinspection GoMixedReceiverTypes,GoErrorStringFormat
func (cste *ChatShareThemeEmoji) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "ChatShareThemeEmoji: не удалось разобрать union-поле %s: %v."
	type chatShareThemeEmojiAlias ChatShareThemeEmoji
	var (
		aux = struct {
			Emojis []json.RawMessage `json:"emojis"`
			*chatShareThemeEmojiAlias
		}{chatShareThemeEmojiAlias: (*chatShareThemeEmojiAlias)(cste)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Emojis) > 0 {
		cste.Emojis = make([]EmojiType, 0, len(aux.Emojis))
		for _, raw := range aux.Emojis {
			var item EmojiType
			if item, err = unmarshalEmojiType(raw); err != nil {
				err = fmt.Errorf(errTemplate, "emojis", err)
				return
			}
			cste.Emojis = append(cste.Emojis, item)
		}
	}
	return
}

// ChatShareThemeUniqueGift Тема на основе уникального подарка, принадлежащего пользователю или чату.
type ChatShareThemeUniqueGift struct {
	// Type Тип темы, всегда “unique_gift”.
	Type string `json:"type"`
	// Gift Подарок.
	Gift UniqueGift `json:"gift"`
}

// ChatShareThemeBackdrops Этот объект содержит список фонов, которые можно использовать как фон темы экрана для отправки ссылки пользователю или чату.
type ChatShareThemeBackdrops struct {
	// Backdrops Список фонов.
	Backdrops []ChatShareThemeBackdrop `json:"backdrops"`
}

// ChatShareThemeBackdrop Этот объект описывает фон, который может использоваться как фон темы экрана для отправки ссылки пользователю или в чат.
type ChatShareThemeBackdrop struct {
	// ID Уникальный идентификатор фона.
	ID int64 `json:"id"`
	// Name Имя фона.
	Name string `json:"name"`
	// Colors Цвета фона.
	Colors UniqueGiftBackdropColors `json:"colors"`
}

// ChatLocation Представляет геопозицию, к которой подключён чат.
type ChatLocation struct {
	// Location Геопозиция, к которой подключена супергруппа. Не может быть геопозицией в реальном времени.
	Location Location `json:"location"`
	// Address Адрес местоположения; 1–64 символа, указанный владельцем чата.
	Address string `json:"address"`
}

// BotCommand Этот объект представляет команду бота.
type BotCommand struct {
	// Command Текст команды; 1-32 символа. Может содержать только строчные английские буквы, цифры и подчёркивания.
	Command string `json:"command"`
	// Description Описание команды; 1–256 символов.
	Description string `json:"description"`
	// IsEphemeral Истина, если команда отправляет эфемерное сообщение, которое видят только отправитель сообщения и бот.
	IsEphemeral bool `json:"is_ephemeral,omitempty"`
}

// BotCommandScopeDefault Представляет область действия команд бота по умолчанию.
type BotCommandScopeDefault struct {
	// Type Тип области, должен быть default.
	Type string `json:"type"`
}

// BotCommandScopeAllPrivateChats Представляет область действия команд бота, охватывающую все личные чаты.
type BotCommandScopeAllPrivateChats struct {
	// Type Тип области, должен быть all_private_chats.
	Type string `json:"type"`
}

// BotCommandScopeAllGroupChats Представляет область действия команд бота, охватывающую все групповые чаты и супергруппы.
type BotCommandScopeAllGroupChats struct {
	// Type Тип области действия, должен быть all_group_chats.
	Type string `json:"type"`
}

// BotCommandScopeAllChatAdministrators Представляет область действия команд бота, охватывающую всех администраторов групповых чатов и супергрупп.
type BotCommandScopeAllChatAdministrators struct {
	// Type Тип области действия, должен быть all_chat_administrators.
	Type string `json:"type"`
}

// BotCommandScopeChat Представляет область действия команд бота, охватывающую конкретный чат.
type BotCommandScopeChat struct {
	// Type Тип области, должен быть chat.
	Type string `json:"type"`
	// ChatID Уникальный идентификатор целевого чата или имя пользователя целевой супергруппы в формате `@username `.
	ChatID ChatID `json:"chat_id"`
}

// BotCommandScopeChatAdministrators Представляет область действия команд бота, охватывающую всех администраторов конкретной группы или супергруппы.
type BotCommandScopeChatAdministrators struct {
	// Type Тип области, должен быть chat_administrators.
	Type string `json:"type"`
	// ChatID Уникальный идентификатор целевого чата или имя пользователя целевой супергруппы в формате `@username `.
	ChatID ChatID `json:"chat_id"`
}

// BotCommandScopeChatMember Представляет область действия команд бота, охватывающую конкретного участника группового чата или супергруппы.
type BotCommandScopeChatMember struct {
	// Type Тип области, должен быть chat_member.
	Type string `json:"type"`
	// ChatID Уникальный идентификатор целевого чата или имя пользователя целевой супергруппы в формате `@username `.
	ChatID ChatID `json:"chat_id"`
	// UserID Уникальный идентификатор целевого пользователя.
	UserID int64 `json:"user_id"`
}

// BotName Этот объект представляет имя бота.
type BotName struct {
	// Name Имя бота.
	Name string `json:"name"`
}

// BotDescription Этот объект представляет описание бота.
type BotDescription struct {
	// Description Описание бота.
	Description string `json:"description"`
}

// BotShortDescription Этот объект представляет краткое описание бота.
type BotShortDescription struct {
	// ShortDescription Краткое описание бота.
	ShortDescription string `json:"short_description"`
}

// ChatOwnerLeft Описывает служебное сообщение об уходе владельца чата из чата.
type ChatOwnerLeft struct {
	// NewOwner Пользователь, который станет новым владельцем чата, если предыдущий владелец не вернётся в чат.
	NewOwner *User `json:"new_owner,omitempty"`
}

// ChatOwnerChanged Описывает служебное сообщение о смене владельца в чате.
type ChatOwnerChanged struct {
	// NewOwner Новый владелец чата.
	NewOwner User `json:"new_owner"`
}

// UserChatBoosts Этот объект представляет список бустов, добавленных пользователем в чат.
type UserChatBoosts struct {
	// Boosts Список бустов, добавленных пользователем в чат.
	Boosts []ChatBoost `json:"boosts"`
}

// Birthdate Описывает дату рождения пользователя.
type Birthdate struct {
	// Day День рождения пользователя; 1–31.
	Day int64 `json:"day"`
	// Month Месяц рождения пользователя; 1-12.
	Month int64 `json:"month"`
	// Year Год рождения пользователя.
	Year int64 `json:"year,omitempty"`
}

// SharedUser Этот объект содержит информацию о пользователе, который был отправлен боту с помощью кнопки KeyboardButtonRequestUsers.
type SharedUser struct {
	// UserID Идентификатор общего пользователя. Это число может иметь более 32 значащих битов, и.
	UserID int64 `json:"user_id"`
	// FirstName Имя пользователя, если имя было запрошено ботом.
	FirstName string `json:"first_name,omitempty"`
	// LastName Фамилия пользователя, если имя было запрошено ботом.
	LastName string `json:"last_name,omitempty"`
	// Username Юзернейм пользователя, если юзернейм был запрошен ботом.
	Username string `json:"username,omitempty"`
	// Photo Доступные размеры фотографии чата, если фотография была запрошена ботом.
	Photo []PhotoSize `json:"photo,omitempty"`
}
