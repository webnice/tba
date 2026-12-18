/*
Package chi — chi-контроллер приёма webhook для регистрации URI-контроллеров
веб-сервера: Controller: ctrl. Webhook. Проверяет маркер пути {token} как
sha256(токен бота), контролирует обновления через общий диспетчер пакета
handlers. Ядро пакета handlers зависимости от chi не имеет.
*/
package chi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/webnice/tba/v11/types"
)

// Тексты ошибок контроллера.
const (
	errToken  = "несовпадение маркера webhook."
	errDecode = "не удалось разобрать обновление."
)

// Processor Обработчик принятых обновлений Telegram.
// Интерфейс реализуется диспетчером *handlers.Handlers, а также любым
// пользовательским обработчиком, например асинхронной постановкой в шину данных.
type Processor interface {
	// ProcessContext Обработка обновления с контекстом HTTP-запроса.
	ProcessContext(ctx context.Context, update *types.Update)
}

// ProcessorFunc Функция-адаптер для реализации интерфейса Processor.
type ProcessorFunc func(ctx context.Context, update *types.Update)

// ProcessContext Вызов функции обработки обновления.
func (f ProcessorFunc) ProcessContext(ctx context.Context, update *types.Update) { f(ctx, update) }

// Controller Контроллер приёма webhook с проверкой маркера пути. Регистрация
// как в проектах wd: Path "/telegram/webhook/{token}", метод POST,
// Controller: ctrl. Webhook.
type Controller struct {
	// hnd Обработчик обновлений.
	hnd Processor
	// tokenHash Маркер пути: sha256(токен) в hex.
	tokenHash string
}

// New Создаёт контроллер: маркер пути {token} сверяется с sha256(токен бота).
// В качестве обработчика принимается *handlers.Handlers или любой Processor.
func New(hnd Processor, token string) (ret *Controller) {
	var (
		sum [sha256.Size]byte
	)

	sum = sha256.Sum256([]byte(token))
	ret = &Controller{hnd: hnd, tokenHash: hex.EncodeToString(sum[:])}

	return
}

// Webhook Обработчик приёма webhook: сверка маркера пути, разбор Update,
// диспетчеризация. Успех — 204 No Content; несовпадение маркера — 405;
// ошибка разбора — 400.
func (c *Controller) Webhook(w http.ResponseWriter, r *http.Request) {
	var (
		update types.Update
		err    error
	)

	if chi.URLParam(r, "token") != c.tokenHash {
		http.Error(w, errToken, http.StatusMethodNotAllowed)
		return
	}
	if err = json.NewDecoder(r.Body).Decode(&update); err != nil {
		http.Error(w, errDecode, http.StatusBadRequest)
		return
	}
	// Диспетчеризация обновления с контекстом HTTP-запроса.
	c.hnd.ProcessContext(r.Context(), &update)
	w.WriteHeader(http.StatusNoContent)
}
