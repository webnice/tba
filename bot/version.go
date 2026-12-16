package bot

// Поддерживаемая версия Bot API.
const botAPIVersion = "10.5"

// Version Возвращает версию Bot API, поддерживаемую библиотекой.
func (api *API) Version() (ret string) {
	ret = botAPIVersion

	return
}
