package types

// ForumTopicCreated Этот объект представляет служебное сообщение о создании новой темы форума в чате.
type ForumTopicCreated struct {
	// Name Имя темы.
	Name string `json:"name"`
	// IconColor Цвет значка темы в формате RGB.
	IconColor int64 `json:"icon_color"`
	// IconCustomEmojiID Уникальный идентификатор пользовательского эмодзи, отображаемого как значок темы.
	IconCustomEmojiID string `json:"icon_custom_emoji_id,omitempty"`
	// IsNameImplicit Истина, если название темы не было явно указано её создателем и, вероятно, должно быть изменено ботом.
	IsNameImplicit bool `json:"is_name_implicit,omitempty"`
}

// ForumTopicClosed Этот объект представляет служебное сообщение о закрытой теме форума в чате. В настоящее время не содержит информации.
type ForumTopicClosed struct{}

// ForumTopicEdited Этот объект представляет служебное сообщение об отредактированной теме форума.
type ForumTopicEdited struct {
	// Name Новое имя темы, если оно было изменено.
	Name string `json:"name,omitempty"`
	// IconCustomEmojiID Новый идентификатор пользовательского эмодзи, показанного в качестве значка темы, если он был изменён; пустая строка, если значок был удалён.
	IconCustomEmojiID string `json:"icon_custom_emoji_id,omitempty"`
}

// ForumTopicReopened Этот объект представляет служебное сообщение о повторно открытой теме форума в чате. В настоящее время не содержит информации.
type ForumTopicReopened struct{}

// GeneralForumTopicHidden Этот объект представляет служебное сообщение о скрытой общей теме форума в чате. В настоящее время не содержит информации.
type GeneralForumTopicHidden struct{}

// GeneralForumTopicUnhidden Этот объект представляет служебное сообщение о показанной общей теме форума в чате. В настоящее время не содержит информации.
type GeneralForumTopicUnhidden struct{}

// ForumTopic Этот объект представляет тему форума.
type ForumTopic struct {
	// MessageThreadID Уникальный идентификатор темы форума.
	MessageThreadID int64 `json:"message_thread_id"`
	// Name Имя темы.
	Name string `json:"name"`
	// IconColor Цвет значка темы в формате RGB.
	IconColor int64 `json:"icon_color"`
	// IconCustomEmojiID Уникальный идентификатор пользовательского эмодзи, отображаемого как значок темы.
	IconCustomEmojiID string `json:"icon_custom_emoji_id,omitempty"`
	// IsNameImplicit Истина, если название темы не было явно указано её создателем и, вероятно, должно быть изменено ботом.
	IsNameImplicit bool `json:"is_name_implicit,omitempty"`
}
