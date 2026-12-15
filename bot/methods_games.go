// Код сгенерирован tools/methodsgen из schema/bot-api.json. НЕ РЕДАКТИРОВАТЬ ВРУЧНУЮ.

package bot

import (
	"fmt"

	"github.com/webnice/tba/v11/types"
)

// GetGameHighScoresRequest Параметры вызова GetGameHighScores.
type GetGameHighScoresRequest struct {
	// Поле user_id.
	UserID int64 `json:"user_id"`
	// Поле chat_id.
	ChatID *int64 `json:"chat_id,omitempty"`
	// Поле message_id.
	MessageID *int64 `json:"message_id,omitempty"`
	// Поле inline_message_id.
	InlineMessageID *string `json:"inline_message_id,omitempty"`
}

// GetGameHighScores Вызов метода Bot API getGameHighScores.
func (api *API) GetGameHighScores(req GetGameHighScoresRequest) (ret []types.GameHighScore, err error) {
	const methodName = "getGameHighScores"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// SendGameRequest Параметры вызова SendGame.
type SendGameRequest struct {
	// Поле business_connection_id.
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	// Поле chat_id.
	ChatID types.ChatID `json:"chat_id"`
	// Поле message_thread_id.
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	// Поле game_short_name.
	GameShortName string `json:"game_short_name"`
	// Поле disable_notification.
	DisableNotification *bool `json:"disable_notification,omitempty"`
	// Поле protect_content.
	ProtectContent *bool `json:"protect_content,omitempty"`
	// Поле allow_paid_broadcast.
	AllowPaidBroadcast *bool `json:"allow_paid_broadcast,omitempty"`
	// Поле message_effect_id.
	MessageEffectID *string `json:"message_effect_id,omitempty"`
	// Поле reply_parameters.
	ReplyParameters *types.ReplyParameters `json:"reply_parameters,omitempty"`
	// Поле reply_markup.
	ReplyMarkup *types.InlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

// Validate Проверка обязательных полей запроса SendGameRequest.
func (r SendGameRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.GameShortName == "" {
		err = fmt.Errorf(errRequiredField, "game_short_name")
		return
	}
	return
}

// SendGame Вызов метода Bot API sendGame.
func (api *API) SendGame(req SendGameRequest) (ret types.Message, err error) {
	const methodName = "sendGame"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// SetGameScoreRequest Параметры вызова SetGameScore.
type SetGameScoreRequest struct {
	// Поле user_id.
	UserID int64 `json:"user_id"`
	// Поле score.
	Score int64 `json:"score"`
	// Поле force.
	Force *bool `json:"force,omitempty"`
	// Поле disable_edit_message.
	DisableEditMessage *bool `json:"disable_edit_message,omitempty"`
	// Поле chat_id.
	ChatID *int64 `json:"chat_id,omitempty"`
	// Поле message_id.
	MessageID *int64 `json:"message_id,omitempty"`
	// Поле inline_message_id.
	InlineMessageID *string `json:"inline_message_id,omitempty"`
}

// SetGameScore Вызов метода Bot API setGameScore.
func (api *API) SetGameScore(req SetGameScoreRequest) (err error) {
	const methodName = "setGameScore"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}
