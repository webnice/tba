package bot

import (
	"github.com/webnice/tba/v11/types"
)

// GetUpdatesRequest Параметры вызова GetUpdates.
type GetUpdatesRequest struct {
	// Offset Идентификатор первого запрашиваемого обновления; отрицательные значения отсчитывают обновления от конца.
	Offset *int32 `json:"offset,omitempty"`
	// Limit Число запрашиваемых обновлений, не более 100.
	Limit *int32 `json:"limit,omitempty"`
	// Timeout Тайм-аут long polling в секундах, 0 — обычный короткий опрос.
	Timeout *int64 `json:"timeout,omitempty"`
	// AllowedUpdates Типы обновлений для получения; пустой слайс — все типы.
	AllowedUpdates []string `json:"allowed_updates,omitempty"`
}

// GetUpdates Получение входящих обновлений. При успехе возвращает список
// обновлений; пустой список означает отсутствие обновлений за время опроса.
func (api *API) GetUpdates(req GetUpdatesRequest) (ret []types.Update, err error) {
	const methodName = "getUpdates"

	err = api.doRequest(api.ctx, methodName, req, &ret)

	return
}

// SetWebhookRequest Параметры вызова SetWebhook. Загрузка сертификата для
// собственного сервера добавляется на этапе поддержки файлов.
type SetWebhookRequest struct {
	// URL HTTPS-адрес для доставки обновлений; пустая строка отключает webhook.
	URL string `json:"url"`
	// Certificate Открытый сертификат собственного сервера для проверки webhook.
	Certificate *types.File `json:"certificate,omitempty"`
	// IPAddress Фиксированный IP-адрес для доставки обновлений вместо резолва адреса из URL.
	IPAddress *string `json:"ip_address,omitempty"`
	// MaxConnections Максимальное число одновременных HTTPS-соединений для доставки обновлений, 1-100.
	MaxConnections *int64 `json:"max_connections,omitempty"`
	// AllowedUpdates Типы обновлений для доставки; пустой слайс — все типы.
	AllowedUpdates []string `json:"allowed_updates,omitempty"`
	// DropPendingUpdates Удаление накопленных обновлений перед включением webhook.
	DropPendingUpdates *bool `json:"drop_pending_updates,omitempty"`
	// SecretToken Секретный токен для проверки подлинности запросов webhook.
	SecretToken *string `json:"secret_token,omitempty"`
}

// SetWebhook Регистрация HTTPS-адреса для доставки обновлений. При успехе
// возвращает true; пустой URL отключает webhook.
func (api *API) SetWebhook(req SetWebhookRequest) (err error) {
	const methodName = "setWebhook"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// DeleteWebhookRequest Параметры вызова DeleteWebhook.
type DeleteWebhookRequest struct {
	// DropPendingUpdates Удаление накопленных обновлений перед отключением webhook.
	DropPendingUpdates *bool `json:"drop_pending_updates,omitempty"`
}

// DeleteWebhook Отключение доставки обновлений через webhook. При успехе возвращает true.
func (api *API) DeleteWebhook(req DeleteWebhookRequest) (err error) {
	const methodName = "deleteWebhook"

	err = api.doRequest(api.ctx, methodName, req, nil)

	return
}

// GetWebhookInfo Получение текущего состояния webhook. При успехе возвращает объект WebhookInfo.
func (api *API) GetWebhookInfo() (ret types.WebhookInfo, err error) {
	const methodName = "getWebhookInfo"

	err = api.doRequest(api.ctx, methodName, struct{}{}, &ret)

	return
}

// GetMe Получение информации о боте. При успехе возвращает объект BotFullInfo.
func (api *API) GetMe() (ret types.BotFullInfo, err error) {
	const methodName = "getMe"

	err = api.doRequest(api.ctx, methodName, struct{}{}, &ret)

	return
}

// LogOut Выход из облачной среды Bot API перед переносом бота на другой локальный сервер.
func (api *API) LogOut() (err error) {
	const methodName = "logOut"

	err = api.doRequest(api.ctx, methodName, struct{}{}, nil)

	return
}

// Close Закрытие экземпляра бота на текущем локальном сервере перед переносом.
func (api *API) Close() (err error) {
	const methodName = "close"

	err = api.doRequest(api.ctx, methodName, struct{}{}, nil)

	return
}
