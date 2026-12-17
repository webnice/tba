package types

// Game Этот объект представляет игру. Используйте BotFather для создания и редактирования игр; их короткие имена будут уникальными идентификаторами.
type Game struct {
	// Title Название игры.
	Title string `json:"title"`
	// Description Описание игры.
	Description string `json:"description"`
	// Photo Фото, которое будет отображаться в сообщении игры в чатах.
	Photo []PhotoSize `json:"photo"`
	// Text Краткое описание игры или рекордов, включённых в сообщение игры. Может автоматически редактироваться для включения текущих рекордов игры.
	Text string `json:"text,omitempty"`
	// TextEntities Специальные сущности, которые встречаются в тексте, такие как имена пользователей, URL, команды бота и т. д.
	TextEntities []MessageEntity `json:"text_entities,omitempty"`
	// Animation Анимация, которая будет отображаться в сообщении игры в чатах. Загрузите через BotFather.
	Animation *Animation `json:"animation,omitempty"`
}

// GameHighScore Этот объект представляет одну строку таблицы лучших результатов игры.
type GameHighScore struct {
	// Position Позиция в таблице рекордов игры.
	Position int64 `json:"position"`
	// User Пользователь.
	User User `json:"user"`
	// Score Счёт.
	Score int64 `json:"score"`
}
