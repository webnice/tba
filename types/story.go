package types

import (
	"encoding/json"
	"fmt"
)

// LocationAddress Описывает физический адрес места.
type LocationAddress struct {
	// CountryCode Двухбуквенный код страны ISO 3166-1 alpha-2 страны, где находится геопозиция.
	CountryCode string `json:"country_code"`
	// State Штат геопозиции.
	State string `json:"state,omitempty"`
	// City Город геопозиции.
	City string `json:"city,omitempty"`
	// Street Уличный адрес места.
	Street string `json:"street,omitempty"`
}

// AreaPosition Описывает положение прямоугольной области на медиа истории или карточке кошелька TON.
type AreaPosition struct {
	// XPercentage Абсцисса центра области в процентах от ширины медиафайла или карточки.
	XPercentage float64 `json:"x_percentage"`
	// YPercentage Ордината центра области в процентах от высоты медиа или карточки.
	YPercentage float64 `json:"y_percentage"`
	// WidthPercentage Ширина прямоугольника области в процентах от ширины медиа или карточки.
	WidthPercentage float64 `json:"width_percentage"`
	// HeightPercentage Высота прямоугольника области в процентах от высоты медиафайла или карточки.
	HeightPercentage float64 `json:"height_percentage"`
	// RotationAngle Угол поворота прямоугольника по часовой стрелке в градусах; 0-360.
	RotationAngle float64 `json:"rotation_angle"`
	// CornerRadiusPercentage Радиус скругления углов прямоугольника в процентах от ширины медиа или карточки.
	CornerRadiusPercentage float64 `json:"corner_radius_percentage"`
}

// StoryAreaTypeLocation Описывает область истории, указывающую на геопозицию. В настоящее время история может иметь до 10 областей геопозиции.
type StoryAreaTypeLocation struct {
	// Type Тип области, всегда “location”.
	Type string `json:"type"`
	// Latitude Широта местоположения в градусах.
	Latitude float64 `json:"latitude"`
	// Longitude Долгота местоположения в градусах.
	Longitude float64 `json:"longitude"`
	// Address Адрес геопозиции.
	Address LocationAddress `json:"address,omitempty"`
}

// StoryAreaTypeSuggestedReaction Описывает область истории, указывающую на предложенную реакцию. В настоящее время история может иметь до 5 областей предложенных реакций.
type StoryAreaTypeSuggestedReaction struct {
	// Type Тип области, всегда “suggested_reaction”.
	Type string `json:"type"`
	// ReactionType Тип реакции.
	ReactionType ReactionType `json:"reaction_type"`
	// IsDark Передайте Истина, если область реакции имеет тёмный фон.
	IsDark bool `json:"is_dark,omitempty"`
	// IsFlipped Передайте Истина, если угол области реакции перевёрнут.
	IsFlipped bool `json:"is_flipped,omitempty"`
}

// UnmarshalJSON Десериализация объекта StoryAreaTypeSuggestedReaction с union-полями.
//
//goland:noinspection GoMixedReceiverTypes,GoErrorStringFormat
func (satr *StoryAreaTypeSuggestedReaction) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "StoryAreaTypeSuggestedReaction: не удалось разобрать union-поле %s: %v."
	type storyAreaTypeSuggestedReactionAlias StoryAreaTypeSuggestedReaction
	var (
		aux = struct {
			ReactionType json.RawMessage `json:"reaction_type"`
			*storyAreaTypeSuggestedReactionAlias
		}{storyAreaTypeSuggestedReactionAlias: (*storyAreaTypeSuggestedReactionAlias)(satr)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.ReactionType) > 0 {
		if satr.ReactionType, err = unmarshalReactionType(aux.ReactionType); err != nil {
			err = fmt.Errorf(errTemplate, "reaction_type", err)
			return
		}
	}

	return
}

// StoryAreaTypeLink Описывает область истории, указывающую на ссылку HTTP или tg://. В настоящее время история может иметь до 3 областей ссылок.
type StoryAreaTypeLink struct {
	// Type Тип области, всегда “link”.
	Type string `json:"type"`
	// URL HTTP или tg:// URL, который откроется при нажатии на область.
	URL string `json:"url"`
}

// StoryAreaTypeWeather Описывает область истории, содержащую информацию о погоде. В настоящее время история может иметь до 3 областей погоды.
type StoryAreaTypeWeather struct {
	// Type Тип области, всегда “weather”.
	Type string `json:"type"`
	// Temperature Температура в градусах Цельсия.
	Temperature float64 `json:"temperature"`
	// Emoji Эмодзи, обозначающий погоду.
	Emoji string `json:"emoji"`
	// BackgroundColor Цвет фона области в формате ARGB.
	BackgroundColor int64 `json:"background_color"`
}

// StoryAreaTypeUniqueGift Описывает область истории, указывающую на уникальный подарок. В настоящее время история может иметь не более 1 области уникального подарка.
type StoryAreaTypeUniqueGift struct {
	// Type Тип области, всегда “unique_gift”.
	Type string `json:"type"`
	// Name Уникальное имя подарка.
	Name string `json:"name"`
}

// StoryArea Описывает кликабельную область на медиа истории.
type StoryArea struct {
	// Position Позиция области.
	Position AreaPosition `json:"position"`
	// Type Тип области.
	Type StoryAreaType `json:"type"`
}

// UnmarshalJSON Десериализация объекта StoryArea с union-полями.
//
//goland:noinspection DuplicatedCode,GoErrorStringFormat
func (sa *StoryArea) UnmarshalJSON(data []byte) (err error) {
	const errTemplate = "StoryArea: не удалось разобрать union-поле %s: %v."
	type storyAreaAlias StoryArea
	var (
		aux = struct {
			Type json.RawMessage `json:"type"`
			*storyAreaAlias
		}{storyAreaAlias: (*storyAreaAlias)(sa)}
	)
	if err = json.Unmarshal(data, &aux); err != nil {
		return
	}
	if len(aux.Type) > 0 {
		if sa.Type, err = unmarshalStoryAreaType(aux.Type); err != nil {
			err = fmt.Errorf(errTemplate, "type", err)
			return
		}
	}

	return
}

// InputProfilePhotoStatic Статичная фотография профиля в формате .JPG.
type InputProfilePhotoStatic struct {
	// Type Тип фото профиля, должно быть static.
	Type string `json:"type"`
	// Photo Статичное фото профиля. Можно передать “attach://<file_attach_name>”, если фото загружено через multipart/form-data под именем <file_attach_name>.
	Photo string `json:"photo"`
}

// InputProfilePhotoAnimated Анимированная фотография профиля в формате MPEG4.
type InputProfilePhotoAnimated struct {
	// Type Тип фото профиля, должно быть animated.
	Type string `json:"type"`
	// Animation Анимированное фото профиля. Можно передать “attach://<file_attach_name>”, если фото загружено через multipart/form-data с именем <file_attach_name>.
	Animation string `json:"animation"`
	// MainFrameTimestamp Метка времени в секундах кадра, который будет использоваться как статичное фото профиля. По умолчанию 0.0.
	MainFrameTimestamp float64 `json:"main_frame_timestamp,omitempty"`
}

// InputStoryContentPhoto Описывает фотографию для публикации в качестве истории.
type InputStoryContentPhoto struct {
	// Type Тип содержимого, должно быть photo.
	Type string `json:"type"`
	// Photo Фото для публикации как история. Размер 1080x1920, не более 10 MB. Можно передать “attach://<file_attach_name>” при загрузке через multipart/form-data.
	Photo string `json:"photo"`
}

// InputStoryContentVideo Описывает видео для публикации в качестве истории.
type InputStoryContentVideo struct {
	// Type Тип содержимого, должно быть video.
	Type string `json:"type"`
	// Video Видео для публикации как история. Размер 720x1280, кодек H.265, MPEG4, до 30 MB. Допустим “attach://<file_attach_name>” при multipart/form-data.
	Video string `json:"video"`
	// Duration Точная длительность видео в секундах; 0-60.
	Duration float64 `json:"duration,omitempty"`
	// CoverFrameTimestamp Метка времени в секундах кадра, который будет использоваться как статичная обложка истории. По умолчанию 0.0.
	CoverFrameTimestamp float64 `json:"cover_frame_timestamp,omitempty"`
	// IsAnimation Передайте Истина, если у видео нет звука.
	IsAnimation bool `json:"is_animation,omitempty"`
}
