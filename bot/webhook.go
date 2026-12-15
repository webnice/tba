package bot

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/webnice/tba/v11/types"
)

// Тексты ошибок обработчика webhook.
const (
	errWebhookMethod = "требуется метод POST."
	errWebhookDecode = "не удалось разобрать обновление."
)

// WebhookHandler Возвращает HTTP-обработчик приёма обновлений Telegram:
// разбирает тело запроса как объект Update и передаёт его в fn вместе с
// контекстом HTTP-запроса. После fn обработчик отвечает 204 No Content;
// ошибка разбора запроса — 400. Для регистрации адреса у Telegram служит
// SetWebhook.
func (api *API) WebhookHandler(fn func(ctx context.Context, update *types.Update)) (ret http.HandlerFunc) {
	ret = func(w http.ResponseWriter, r *http.Request) {
		var (
			update types.Update
			err    error
		)

		if r.Method != http.MethodPost {
			http.Error(w, errWebhookMethod, http.StatusMethodNotAllowed)
			return
		}
		if err = json.NewDecoder(r.Body).Decode(&update); err != nil {
			http.Error(w, errWebhookDecode, http.StatusBadRequest)
			return
		}
		// Передача обновления обработчику с контекстом HTTP-запроса.
		fn(r.Context(), &update)
		w.WriteHeader(http.StatusNoContent)
	}

	return
}
