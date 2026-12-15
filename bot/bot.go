package bot

// API Клиент Bot API.
type API struct {
	// Токен бота.
	token string
	// Шаблон адреса методов API.
	endpointApi string
	// Шаблон адреса файлов API.
	endpointFile string
}

// Option Функция настройки клиента Bot API.
type Option func(*API)

// New Создаёт клиент Bot API по токену бота и необязательным опциям.
// Сетевые вызовы не выполняются.
func New(token string, opt ...Option) (api *API, err error) {
	var (
		cur Option
	)

	// Создание клиента со значениями по умолчанию.
	api = &API{
		token:        token,
		endpointApi:  defaultEndpointApi,
		endpointFile: defaultEndpointFile,
	}
	// Применение опций настройки.
	for _, cur = range opt {
		cur(api)
	}

	return
}
