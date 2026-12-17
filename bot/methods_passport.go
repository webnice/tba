// Код сгенерирован tools/methodsgen из schema/bot-api.json. НЕ РЕДАКТИРОВАТЬ ВРУЧНУЮ.

package bot

import "github.com/webnice/tba/v11/types"

// SetPassportDataErrorsRequest Параметры вызова SetPassportDataErrors.
type SetPassportDataErrorsRequest struct {
	// Поле user_id.
	UserID int64 `json:"user_id"`
	// Поле errors.
	Errors []types.PassportElementError `json:"errors"`
}

// SetPassportDataErrors Вызов метода Bot API setPassportDataErrors.
func (api *API) SetPassportDataErrors(req SetPassportDataErrorsRequest) (err error) {
	const methodName = "setPassportDataErrors"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}
