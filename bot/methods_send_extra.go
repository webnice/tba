package bot

import (
	"errors"

	"github.com/webnice/tba/v11/types"
)

// SendLocationRequest Параметры вызова SendLocation.
type SendLocationRequest struct {
	// BusinessConnectionID Уникальный идентификатор бизнес-подключения, от имени которого будет отправлено сообщение.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// ChatID Уникальный идентификатор целевого чата или имя пользователя целевого бота, супергруппы или канала в формате @username.
	ChatID *types.ChatID `json:"chat_id,omitempty"`
	// MessageThreadID Уникальный идентификатор целевой темы форума; только для супергрупп форумов и личных чатов с включённым режимом тем.
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// DirectMessagesTopicID Идентификатор темы прямых сообщений, в которую будет отправлено сообщение; обязателен для чата прямых сообщений.
	DirectMessagesTopicID *int64 `json:"direct_messages_topic_id,omitempty"`
	// EphemeralMessageParameters Параметры эфемерного сообщения для отправки.
	EphemeralMessageParameters *types.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	// Latitude Широта местоположения.
	Latitude float64 `json:"latitude"`
	// Longitude Долгота местоположения.
	Longitude float64 `json:"longitude"`
	// HorizontalAccuracy Радиус неопределённости геопозиции в метрах; 0-1500.
	HorizontalAccuracy *float64 `json:"horizontal_accuracy,omitempty"`
	// LivePeriod Период в секундах, в течение которого геопозиция будет обновляться.
	LivePeriod *int64 `json:"live_period,omitempty"`
	// Heading Для живых геопозиций — направление движения пользователя в градусах; от 1 до 360.
	Heading *int64 `json:"heading,omitempty"`
	// ProximityAlertRadius Для живых геопозиций — максимальное расстояние для оповещений о приближении в метрах; от 1 до 100000.
	ProximityAlertRadius *int64 `json:"proximity_alert_radius,omitempty"`
	// DisableNotification Отправляет сообщение бесшумно.
	DisableNotification *bool `json:"disable_notification,omitempty"`
	// ProtectContent Защищает содержимое отправленного сообщения от пересылки и сохранения.
	ProtectContent *bool `json:"protect_content,omitempty"`
	// AllowPaidBroadcast Разрешает до 1000 сообщений в секунду за плату в Telegram Stars.
	AllowPaidBroadcast *bool `json:"allow_paid_broadcast,omitempty"`
	// MessageEffectID Уникальный идентификатор эффекта сообщения; только для личных чатов.
	MessageEffectID *string `json:"message_effect_id,omitempty"`
	// SuggestedPostParameters Параметры предлагаемой публикации; только для чатов прямых сообщений.
	SuggestedPostParameters *types.SuggestedPostParameters `json:"suggested_post_parameters,omitempty"`
	// ReplyParameters Описание сообщения, на которое нужно ответить.
	ReplyParameters *types.ReplyParameters `json:"reply_parameters,omitempty"`
	// ReplyMarkup Дополнительные параметры интерфейса сообщения.
	ReplyMarkup types.ReplyMarkup `json:"reply_markup,omitempty"`
}

// SendLocation Отправка геопозиции. При успехе возвращает отправленное сообщение.
func (api *API) SendLocation(req SendLocationRequest) (ret types.Message, err error) {
	const methodName = "sendLocation"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// SendVenueRequest Параметры вызова SendVenue.
type SendVenueRequest struct {
	// BusinessConnectionID Уникальный идентификатор бизнес-подключения, от имени которого будет отправлено сообщение.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// ChatID Уникальный идентификатор целевого чата или имя пользователя целевого бота, супергруппы или канала в формате @username.
	ChatID *types.ChatID `json:"chat_id,omitempty"`
	// MessageThreadID Уникальный идентификатор целевой темы форума; только для супергрупп форумов и личных чатов с включённым режимом тем.
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// DirectMessagesTopicID Идентификатор темы прямых сообщений, в которую будет отправлено сообщение; обязателен для чата прямых сообщений.
	DirectMessagesTopicID *int64 `json:"direct_messages_topic_id,omitempty"`
	// EphemeralMessageParameters Параметры эфемерного сообщения для отправки.
	EphemeralMessageParameters *types.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	// Latitude Широта места проведения.
	Latitude float64 `json:"latitude"`
	// Longitude Долгота места проведения.
	Longitude float64 `json:"longitude"`
	// Title Название места проведения.
	Title string `json:"title"`
	// Address Адрес места проведения.
	Address string `json:"address"`
	// FoursquareID Идентификатор места проведения в Foursquare.
	FoursquareID *string `json:"foursquare_id,omitempty"`
	// FoursquareType Тип места проведения в Foursquare, если известен.
	FoursquareType *string `json:"foursquare_type,omitempty"`
	// GooglePlaceID Идентификатор места проведения в Google Places.
	GooglePlaceID *string `json:"google_place_id,omitempty"`
	// GooglePlaceType Тип места проведения в Google Places.
	GooglePlaceType *string `json:"google_place_type,omitempty"`
	// DisableNotification Отправляет сообщение бесшумно.
	DisableNotification *bool `json:"disable_notification,omitempty"`
	// ProtectContent Защищает содержимое отправленного сообщения от пересылки и сохранения.
	ProtectContent *bool `json:"protect_content,omitempty"`
	// AllowPaidBroadcast Разрешает до 1000 сообщений в секунду за плату в Telegram Stars.
	AllowPaidBroadcast *bool `json:"allow_paid_broadcast,omitempty"`
	// MessageEffectID Уникальный идентификатор эффекта сообщения; только для личных чатов.
	MessageEffectID *string `json:"message_effect_id,omitempty"`
	// SuggestedPostParameters Параметры предлагаемой публикации; только для чатов прямых сообщений.
	SuggestedPostParameters *types.SuggestedPostParameters `json:"suggested_post_parameters,omitempty"`
	// ReplyParameters Описание сообщения, на которое нужно ответить.
	ReplyParameters *types.ReplyParameters `json:"reply_parameters,omitempty"`
	// ReplyMarkup Дополнительные параметры интерфейса сообщения.
	ReplyMarkup types.ReplyMarkup `json:"reply_markup,omitempty"`
}

// Validate Проверка обязательных полей запроса.
func (r SendVenueRequest) Validate() (err error) {
	const (
		errEmptyTitle   = "параметр title не может быть пустым"
		errEmptyAddress = "параметр address не может быть пустым"
	)

	switch {
	case r.Title == "":
		err = errors.New(errEmptyTitle)
	case r.Address == "":
		err = errors.New(errEmptyAddress)
	}

	return
}

// SendVenue Отправка информации о месте проведения. При успехе возвращает
// отправленное сообщение.
func (api *API) SendVenue(req SendVenueRequest) (ret types.Message, err error) {
	const methodName = "sendVenue"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// SendContactRequest Параметры вызова SendContact.
type SendContactRequest struct {
	// BusinessConnectionID Уникальный идентификатор бизнес-подключения, от имени которого будет отправлено сообщение.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// ChatID Уникальный идентификатор целевого чата или имя пользователя целевого бота, супергруппы или канала в формате @username.
	ChatID *types.ChatID `json:"chat_id,omitempty"`
	// MessageThreadID Уникальный идентификатор целевой темы форума; только для супергрупп форумов и личных чатов с включённым режимом тем.
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// DirectMessagesTopicID Идентификатор темы прямых сообщений, в которую будет отправлено сообщение; обязателен для чата прямых сообщений.
	DirectMessagesTopicID *int64 `json:"direct_messages_topic_id,omitempty"`
	// EphemeralMessageParameters Параметры эфемерного сообщения для отправки.
	EphemeralMessageParameters *types.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	// PhoneNumber Номер телефона контакта.
	PhoneNumber string `json:"phone_number"`
	// FirstName Имя контакта.
	FirstName string `json:"first_name"`
	// LastName Фамилия контакта.
	LastName *string `json:"last_name,omitempty"`
	// Vcard Дополнительные данные о контакте в форме vCard, 0–2048 байт.
	Vcard *string `json:"vcard,omitempty"`
	// DisableNotification Отправляет сообщение бесшумно.
	DisableNotification *bool `json:"disable_notification,omitempty"`
	// ProtectContent Защищает содержимое отправленного сообщения от пересылки и сохранения.
	ProtectContent *bool `json:"protect_content,omitempty"`
	// AllowPaidBroadcast Разрешает до 1000 сообщений в секунду за плату в Telegram Stars.
	AllowPaidBroadcast *bool `json:"allow_paid_broadcast,omitempty"`
	// MessageEffectID Уникальный идентификатор эффекта сообщения; только для личных чатов.
	MessageEffectID *string `json:"message_effect_id,omitempty"`
	// SuggestedPostParameters Параметры предлагаемой публикации; только для чатов прямых сообщений.
	SuggestedPostParameters *types.SuggestedPostParameters `json:"suggested_post_parameters,omitempty"`
	// ReplyParameters Описание сообщения, на которое нужно ответить.
	ReplyParameters *types.ReplyParameters `json:"reply_parameters,omitempty"`
	// ReplyMarkup Дополнительные параметры интерфейса сообщения.
	ReplyMarkup types.ReplyMarkup `json:"reply_markup,omitempty"`
}

// Validate Проверка обязательных полей запроса.
func (r SendContactRequest) Validate() (err error) {
	const (
		errEmptyPhoneNumber = "параметр phone_number не может быть пустым"
		errEmptyFirstName   = "параметр first_name не может быть пустым"
	)

	switch {
	case r.PhoneNumber == "":
		err = errors.New(errEmptyPhoneNumber)
	case r.FirstName == "":
		err = errors.New(errEmptyFirstName)
	}

	return
}

// SendContact Отправка контактной информации. При успехе возвращает
// отправленное сообщение.
func (api *API) SendContact(req SendContactRequest) (ret types.Message, err error) {
	const methodName = "sendContact"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// SendPollRequest Параметры вызова SendPoll.
type SendPollRequest struct {
	// BusinessConnectionID Уникальный идентификатор бизнес-подключения, от имени которого будет отправлено сообщение.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// ChatID Уникальный идентификатор целевого чата или имя пользователя целевого бота, супергруппы или канала в формате @username.
	ChatID types.ChatID `json:"chat_id"`
	// MessageThreadID Уникальный идентификатор целевой темы форума; только для супергрупп форумов и личных чатов с включённым режимом тем.
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// Question Вопрос опроса, 1-300 символов.
	Question string `json:"question"`
	// QuestionParseMode Режим разбора сущностей в вопросе опроса.
	QuestionParseMode *string `json:"question_parse_mode,omitempty"`
	// QuestionEntities Список специальных сущностей, встречающихся в вопросе опроса; можно указать вместо QuestionParseMode.
	QuestionEntities []types.MessageEntity `json:"question_entities,omitempty"`
	// Options Список из 1–12 вариантов ответа опроса.
	Options []types.InputPollOption `json:"options"`
	// IsAnonymous Истина, если опрос должен быть анонимным.
	IsAnonymous *bool `json:"is_anonymous,omitempty"`
	// Type Тип опроса, “quiz” или “regular”, по умолчанию “regular”.
	Type *string `json:"type,omitempty"`
	// AllowsMultipleAnswers Истина, если опрос разрешает несколько ответов.
	AllowsMultipleAnswers *bool `json:"allows_multiple_answers,omitempty"`
	// AllowsRevoting Истина, если опрос разрешает изменять выбранные варианты ответа.
	AllowsRevoting *bool `json:"allows_revoting,omitempty"`
	// ShuffleOptions Истина, если варианты опроса должны показываться в случайном порядке.
	ShuffleOptions *bool `json:"shuffle_options,omitempty"`
	// AllowAddingOptions Истина, если варианты ответа можно добавлять в опрос после создания.
	AllowAddingOptions *bool `json:"allow_adding_options,omitempty"`
	// HideResultsUntilCloses Истина, если результаты опроса должны показываться только после закрытия опроса.
	HideResultsUntilCloses *bool `json:"hide_results_until_closes,omitempty"`
	// MembersOnly Истина, если голосование ограничено пользователями, состоящими в чате более 24 часов; только для чатов каналов.
	MembersOnly *bool `json:"members_only,omitempty"`
	// CountryCodes Список двухбуквенных кодов стран ISO 3166-1 alpha-2, 0–12 кодов.
	CountryCodes []string `json:"country_codes,omitempty"`
	// CorrectOptionIDs Монотонно возрастающие идентификаторы с нумерацией от 0 правильных вариантов ответа; требуется для викторин.
	CorrectOptionIDs []int64 `json:"correct_option_ids,omitempty"`
	// Explanation Текст, показываемый при неверном ответе или нажатии значка лампы в викторине, 0-200 символов.
	Explanation *string `json:"explanation,omitempty"`
	// ExplanationParseMode Режим разбора сущностей в пояснении опроса.
	ExplanationParseMode *string `json:"explanation_parse_mode,omitempty"`
	// ExplanationEntities Список специальных сущностей, встречающихся в пояснении опроса; можно указать вместо ExplanationParseMode.
	ExplanationEntities []types.MessageEntity `json:"explanation_entities,omitempty"`
	// ExplanationMedia Медиа, добавленное в пояснение викторины.
	ExplanationMedia *types.InputPollMedia `json:"explanation_media,omitempty"`
	// OpenPeriod Длительность активности опроса в секундах после создания, 5–2628000; нельзя использовать вместе с CloseDate.
	OpenPeriod *int64 `json:"open_period,omitempty"`
	// CloseDate Момент времени (Unix timestamp), когда опрос будет автоматически закрыт; нельзя использовать вместе с OpenPeriod.
	CloseDate *int64 `json:"close_date,omitempty"`
	// IsClosed Истина, если опрос нужно немедленно закрыть.
	IsClosed *bool `json:"is_closed,omitempty"`
	// Description Описание опроса, который нужно отправить, 0–1024 символов после разбора сущностей.
	Description *string `json:"description,omitempty"`
	// DescriptionParseMode Режим разбора сущностей в описании опроса.
	DescriptionParseMode *string `json:"description_parse_mode,omitempty"`
	// DescriptionEntities Список специальных сущностей, встречающихся в описании опроса; можно указать вместо DescriptionParseMode.
	DescriptionEntities []types.MessageEntity `json:"description_entities,omitempty"`
	// Media Медиа, добавленное в описание опроса.
	Media *types.InputPollMedia `json:"media,omitempty"`
	// DisableNotification Отправляет сообщение бесшумно.
	DisableNotification *bool `json:"disable_notification,omitempty"`
	// ProtectContent Защищает содержимое отправленного сообщения от пересылки и сохранения.
	ProtectContent *bool `json:"protect_content,omitempty"`
	// AllowPaidBroadcast Разрешает до 1000 сообщений в секунду за плату в Telegram Stars.
	AllowPaidBroadcast *bool `json:"allow_paid_broadcast,omitempty"`
	// MessageEffectID Уникальный идентификатор эффекта сообщения; только для личных чатов.
	MessageEffectID *string `json:"message_effect_id,omitempty"`
	// ReplyParameters Описание сообщения, на которое нужно ответить.
	ReplyParameters *types.ReplyParameters `json:"reply_parameters,omitempty"`
	// ReplyMarkup Дополнительные параметры интерфейса сообщения.
	ReplyMarkup types.ReplyMarkup `json:"reply_markup,omitempty"`
}

// Validate Проверка обязательных полей запроса.
func (r SendPollRequest) Validate() (err error) {
	const (
		errEmptyQuestion    = "параметр question не может быть пустым"
		errOptionsRequired  = "параметр options не может быть пустым"
		errOptionsTooMany   = "параметр options должен содержать не более 12 элементов"
		maxPollOptionsCount = 12
	)

	switch {
	case r.Question == "":
		err = errors.New(errEmptyQuestion)
	case len(r.Options) == 0:
		err = errors.New(errOptionsRequired)
	case len(r.Options) > maxPollOptionsCount:
		err = errors.New(errOptionsTooMany)
	}

	return
}

// SendPoll Отправка опроса. При успехе возвращает отправленное сообщение.
func (api *API) SendPoll(req SendPollRequest) (ret types.Message, err error) {
	const methodName = "sendPoll"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// SendDiceRequest Параметры вызова SendDice.
type SendDiceRequest struct {
	// BusinessConnectionID Уникальный идентификатор бизнес-подключения, от имени которого будет отправлено сообщение.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// ChatID Уникальный идентификатор целевого чата или имя пользователя целевого бота, супергруппы или канала в формате @username.
	ChatID types.ChatID `json:"chat_id"`
	// MessageThreadID Уникальный идентификатор целевой темы форума; только для супергрупп форумов и личных чатов с включённым режимом тем.
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// DirectMessagesTopicID Идентификатор темы прямых сообщений, в которую будет отправлено сообщение; обязателен для чата прямых сообщений.
	DirectMessagesTopicID *int64 `json:"direct_messages_topic_id,omitempty"`
	// Emoji Эмодзи, на котором основана анимация броска игральной кости.
	Emoji *string `json:"emoji,omitempty"`
	// DisableNotification Отправляет сообщение бесшумно.
	DisableNotification *bool `json:"disable_notification,omitempty"`
	// ProtectContent Защищает содержимое отправленного сообщения от пересылки.
	ProtectContent *bool `json:"protect_content,omitempty"`
	// AllowPaidBroadcast Разрешает до 1000 сообщений в секунду за плату в Telegram Stars.
	AllowPaidBroadcast *bool `json:"allow_paid_broadcast,omitempty"`
	// MessageEffectID Уникальный идентификатор эффекта сообщения; только для личных чатов.
	MessageEffectID *string `json:"message_effect_id,omitempty"`
	// SuggestedPostParameters Параметры предлагаемой публикации; только для чатов прямых сообщений.
	SuggestedPostParameters *types.SuggestedPostParameters `json:"suggested_post_parameters,omitempty"`
	// ReplyParameters Описание сообщения, на которое нужно ответить.
	ReplyParameters *types.ReplyParameters `json:"reply_parameters,omitempty"`
	// ReplyMarkup Дополнительные параметры интерфейса сообщения.
	ReplyMarkup types.ReplyMarkup `json:"reply_markup,omitempty"`
}

// SendDice Отправка игральной кости. При успехе возвращает отправленное сообщение.
func (api *API) SendDice(req SendDiceRequest) (ret types.Message, err error) {
	const methodName = "sendDice"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// SendChatActionRequest Параметры вызова SendChatAction.
type SendChatActionRequest struct {
	// BusinessConnectionID Уникальный идентификатор бизнес-подключения, от имени которого будет отправлено действие.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// ChatID Уникальный идентификатор целевого чата или имя пользователя целевого бота или супергруппы в формате @username.
	ChatID types.ChatID `json:"chat_id"`
	// MessageThreadID Уникальный идентификатор целевой темы форума; только для супергрупп и личных чатов с включённым режимом тем.
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// Action Тип действия для трансляции.
	Action string `json:"action"`
}

// Validate Проверка обязательных полей запроса.
func (r SendChatActionRequest) Validate() (err error) {
	const errEmptyAction = "параметр action не может быть пустым"

	if r.Action == "" {
		err = errors.New(errEmptyAction)
	}

	return
}

// SendChatAction Отправка действия чата. При успехе возвращает true.
func (api *API) SendChatAction(req SendChatActionRequest) (err error) {
	const methodName = "sendChatAction"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}
