package types

// BusinessIntro Содержит информацию о настройках стартовой страницы бизнес-аккаунта Telegram.
type BusinessIntro struct {
	// Title Заголовочный текст бизнес-приветствия.
	Title string `json:"title,omitempty"`
	// Message Текст сообщения бизнес-приветствия.
	Message string `json:"message,omitempty"`
	// Sticker Стикер бизнес-вступления.
	Sticker *Sticker `json:"sticker,omitempty"`
}

// BusinessLocation Содержит информацию о геопозиции бизнес-аккаунта Telegram.
type BusinessLocation struct {
	// Address Адрес бизнеса.
	Address string `json:"address"`
	// Location Местоположение бизнеса.
	Location *Location `json:"location,omitempty"`
}

// BusinessOpeningHoursInterval Описывает интервал времени, в течение которого бизнес открыт.
type BusinessOpeningHoursInterval struct {
	// OpeningMinute Порядковый номер минуты в неделе, начиная с понедельника, отмечающий начало интервала времени, когда бизнес открыт; 0 - 7 * 24 * 60.
	OpeningMinute int64 `json:"opening_minute"`
	// ClosingMinute Порядковый номер минуты в неделе, начиная с понедельника, отмечающий конец интервала времени, когда бизнес открыт; 0 - 8 * 24 * 60.
	ClosingMinute int64 `json:"closing_minute"`
}

// BusinessOpeningHours Описывает часы работы бизнеса.
type BusinessOpeningHours struct {
	// TimeZoneName Уникальное имя часового пояса, для которого определены часы работы.
	TimeZoneName string `json:"time_zone_name"`
	// OpeningHours Список временных интервалов с часами работы бизнеса.
	OpeningHours []BusinessOpeningHoursInterval `json:"opening_hours"`
}

// BusinessBotRights Представляет права бизнес-бота.
type BusinessBotRights struct {
	// CanReply Истина, если бот может отправлять и редактировать сообщения в личных чатах, в которых были входящие сообщения за последние 24 часа.
	CanReply bool `json:"can_reply,omitempty"`
	// CanReadMessages Истина, если бот может помечать входящие личные сообщения как прочитанные.
	CanReadMessages bool `json:"can_read_messages,omitempty"`
	// CanDeleteSentMessages Истина, если бот может удалять сообщения, отправленные ботом.
	CanDeleteSentMessages bool `json:"can_delete_sent_messages,omitempty"`
	// CanDeleteAllMessages Истина, если бот может удалять все личные сообщения в управляемых чатах.
	CanDeleteAllMessages bool `json:"can_delete_all_messages,omitempty"`
	// CanEditName Истина, если бот может редактировать имя и фамилию бизнес-аккаунта.
	CanEditName bool `json:"can_edit_name,omitempty"`
	// CanEditBio Истина, если бот может редактировать биографию бизнес-аккаунта.
	CanEditBio bool `json:"can_edit_bio,omitempty"`
	// CanEditProfilePhoto Истина, если бот может редактировать фото профиля бизнес-аккаунта.
	CanEditProfilePhoto bool `json:"can_edit_profile_photo,omitempty"`
	// CanEditUsername Истина, если бот может редактировать имя пользователя бизнес-аккаунта.
	CanEditUsername bool `json:"can_edit_username,omitempty"`
	// CanChangeGiftSettings Истина, если бот может изменять настройки конфиденциальности, относящиеся к подаркам, для бизнес-аккаунта.
	CanChangeGiftSettings bool `json:"can_change_gift_settings,omitempty"`
	// CanViewGiftsAndStars Истина, если бот может просматривать подарки и количество Telegram Stars, принадлежащих бизнес-аккаунту.
	CanViewGiftsAndStars bool `json:"can_view_gifts_and_stars,omitempty"`
	// CanConvertGiftsToStars Истина, если бот может конвертировать обычные подарки, принадлежащие бизнес-аккаунту, в Telegram Stars.
	CanConvertGiftsToStars bool `json:"can_convert_gifts_to_stars,omitempty"`
	// CanTransferAndUpgradeGifts Истина, если бот может передавать и улучшать подарки, принадлежащие бизнес-аккаунту.
	CanTransferAndUpgradeGifts bool `json:"can_transfer_and_upgrade_gifts,omitempty"`
	// CanTransferStars Истина, если бот может переводить Telegram Stars, полученные бизнес-аккаунтом, на свой собственный аккаунт или использовать их для улучшения и передачи подарков.
	CanTransferStars bool `json:"can_transfer_stars,omitempty"`
	// CanManageStories Истина, если бот может публиковать, редактировать и удалять истории от имени бизнес-аккаунта.
	CanManageStories bool `json:"can_manage_stories,omitempty"`
}

// BusinessConnection Описывает подключение бота к бизнес-аккаунту.
type BusinessConnection struct {
	// ID Уникальный идентификатор бизнес-подключения.
	ID string `json:"id"`
	// User Пользователь бизнес-аккаунта, создавший бизнес-подключение.
	User User `json:"user"`
	// UserChatID Идентификатор личного чата с пользователем, создавшим бизнес-подключение.
	UserChatID int64 `json:"user_chat_id"`
	// Date Дата установления подключения в формате Unix-времени.
	Date Time `json:"date"`
	// Rights Права бизнес-бота.
	Rights *BusinessBotRights `json:"rights,omitempty"`
	// IsEnabled Истина, если подключение активно.
	IsEnabled bool `json:"is_enabled"`
}

// BusinessMessagesDeleted Этот объект получается, когда сообщения удаляются из подключённого бизнес-аккаунта.
type BusinessMessagesDeleted struct {
	// BusinessConnectionID Уникальный идентификатор бизнес-подключения.
	BusinessConnectionID string `json:"business_connection_id"`
	// Chat Информация о чате в бизнес-аккаунте. У бота может не быть доступа к чату или соответствующему пользователю.
	Chat Chat `json:"chat"`
	// MessageIDs Список идентификаторов удалённых сообщений в чате бизнес-аккаунта.
	MessageIDs []int64 `json:"message_ids"`
}
