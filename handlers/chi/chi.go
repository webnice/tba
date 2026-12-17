/*
Package chi — chi-контроллер приёма webhook для регистрации URI-контроллеров
веб-сервера: Controller: ctrl. Webhook. Проверяет маркер пути {token} как
sha256(токен бота), контролирует обновления через общий диспетчер пакета
handlers. Ядро пакета handlers зависимости от chi не имеет.
*/
package chi

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/webnice/tba/v11/handlers"
	"github.com/webnice/tba/v11/types"
)

// Тексты ошибок контроллера.
const (
	errToken  = "несовпадение маркера webhook."
	errDecode = "не удалось разобрать обновление."
)

// Controller Контроллер приёма webhook с проверкой маркера пути. Регистрация
// как в проектах wd: Path "/telegram/webhook/{token}", метод POST,
// Controller: ctrl. Webhook.
type Controller struct {
	// hnd Диспетчер событий.
	hnd *handlers.Handlers
	// tokenHash Маркер пути: sha256(токен) в hex.
	tokenHash string
}

// New Создаёт контроллер: маркер пути {token} сверяется с sha256(токен бота).
func New(hnd *handlers.Handlers, token string) (ret *Controller) {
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
