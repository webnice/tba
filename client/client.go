package client

// API Клиент Client API.
type API struct {
	// Идентификатор приложения Telegram.
	appID int
	// Хеш приложения Telegram.
	appHash string
}

// Option Функция настройки клиента.
type Option func(*API)

// NewClient Создаёт клиент Client API.
func NewClient(appID int, appHash string, opt ...Option) (api *API, err error) {
	var (
		cur Option
	)

	api = &API{
		appID:   appID,
		appHash: appHash,
	}
	for _, cur = range opt {
		cur(api)
	}
	return
}
