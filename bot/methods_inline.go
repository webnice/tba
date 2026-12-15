// Код сгенерирован tools/methodsgen из schema/bot-api.json. НЕ РЕДАКТИРОВАТЬ ВРУЧНУЮ.

package bot

import (
	"fmt"

	"github.com/webnice/tba/v11/types"
)

// AnswerInlineQueryRequest Параметры вызова AnswerInlineQuery.
type AnswerInlineQueryRequest struct {
	// Поле inline_query_id.
	InlineQueryID string `json:"inline_query_id"`
	// Поле results.
	Results []types.InlineQueryResult `json:"results"`
	// Поле cache_time.
	CacheTime *int64 `json:"cache_time,omitempty"`
	// Поле is_personal.
	IsPersonal *bool `json:"is_personal,omitempty"`
	// Поле next_offset.
	NextOffset *string `json:"next_offset,omitempty"`
	// Поле button.
	Button *types.InlineQueryResultsButton `json:"button,omitempty"`
}

// Validate Проверка обязательных полей запроса AnswerInlineQueryRequest.
func (r AnswerInlineQueryRequest) Validate() (err error) {
	const errRequiredField = "параметр %s не может быть пустым"

	if r.InlineQueryID == "" {
		err = fmt.Errorf(errRequiredField, "inline_query_id")
		return
	}
	return
}

// AnswerInlineQuery Вызов метода Bot API answerInlineQuery.
func (api *API) AnswerInlineQuery(req AnswerInlineQueryRequest) (err error) {
	const methodName = "answerInlineQuery"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}
