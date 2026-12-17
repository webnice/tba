package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/webnice/tba/v11/types"
)

// Тексты и заголовки обработчика webhook.
const (
	errWebhookMethod  = "требуется метод POST."
	errWebhookDecode  = "не удалось разобрать обновление."
	errWebhookSecret  = "несовпадение секретного токена."
	headerSecretToken = "X-Telegram-Bot-Api-Secret-Token"
)

// Конфигурация обработчика webhook.
type webhookConfiguration struct {
	// secretToken Ожидаемое значение заголовка X-Telegram-Bot-Api-Secret-Token.
	secretToken string
}

// WebhookOption Функция настройки обработчика webhook.
type WebhookOption func(cfg *webhookConfiguration)

// WithSecretToken Включает проверку официального заголовка
// X-Telegram-Bot-Api-Secret-Token; значение должно совпадать с переданным в
// SetWebhookRequest.SecretToken.
func WithSecretToken(token string) (ret WebhookOption) {
	ret = func(cfg *webhookConfiguration) {
		cfg.secretToken = token
	}

	return
}

// WebhookHandler Возвращает HTTP-обработчик приёма обновлений Telegram.
// Разбирает тело запроса как Update и прогоняет через диспетчер с контекстом
// HTTP-запроса. Успех — 204 No Content. Совместим с регистрацией контроллеров
// веб-сервера: Controller: hnd.WebhookHandler().ServeHTTP.
func (h *Handlers) WebhookHandler(opt ...WebhookOption) (ret http.Handler) {
	var (
		cfg   webhookConfiguration
		cur   WebhookOption
		mutex http.HandlerFunc
	)

	for _, cur = range opt {
		cur(&cfg)
	}
	mutex = func(w http.ResponseWriter, r *http.Request) {
		var (
			update types.Update
			err    error
		)

		if r.Method != http.MethodPost {
			http.Error(w, errWebhookMethod, http.StatusMethodNotAllowed)
			return
		}
		if cfg.secretToken != "" && r.Header.Get(headerSecretToken) != cfg.secretToken {
			http.Error(w, errWebhookSecret, http.StatusUnauthorized)
			return
		}
		if err = json.NewDecoder(r.Body).Decode(&update); err != nil {
			http.Error(w, errWebhookDecode, http.StatusBadRequest)
			return
		}
		// Обработка обновления с контекстом HTTP-запроса.
		h.process(r.Context(), &update)
		w.WriteHeader(http.StatusNoContent)
	}
	ret = mutex

	return
}
