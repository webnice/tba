package types

import (
	"encoding/json"
	"fmt"
)

// ReactionTypeEmoji Реакция основана на эмодзи.
type ReactionTypeEmoji struct {
	// Type Тип реакции, всегда “emoji”.
	Type string `json:"type"`
	// Emoji Эмодзи реакции.
	Emoji string `json:"emoji"`
}

// ReactionTypeCustomEmoji Реакция основана на пользовательском эмодзи.
type ReactionTypeCustomEmoji struct {
	// Type Тип реакции, всегда “custom_emoji”.
	Type string `json:"type"`
	// CustomEmojiID Идентификатор пользовательского эмодзи.
	CustomEmojiID string `json:"custom_emoji_id"`
}

// ReactionTypePaid Реакция платная.
type ReactionTypePaid struct {
	// Type Тип реакции, всегда “paid”.
	Type string `json:"type"`
}

// ReactionCount Представляет реакцию, добавленную к сообщению, вместе с числом раз, которое она была добавлена.
type ReactionCount struct {
	// Type Тип реакции.
	Type ReactionType `json:"type"`
	// TotalCount Количество раз, когда была добавлена реакция.
	TotalCount int64 `json:"total_count"`
}

// UnmarshalJSON Десериализация объекта ReactionCount с union-полями.
//
//goland:noinspection DuplicatedCode
func (rc *ReactionCount) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "ReactionCount: не удалось разобрать union-поле %s: %v."
	type reactionCountAlias ReactionCount
	var (
		aux = struct {
			Type json.RawMessage `json:"type"`
			*reactionCountAlias
		}{reactionCountAlias: (*reactionCountAlias)(rc)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Type) > 0 {
		if rc.Type, err = unmarshalReactionType(aux.Type); err != nil {
			err = fmt.Errorf(errTemplate, "type", err)
			return
		}
	}

	return
}
