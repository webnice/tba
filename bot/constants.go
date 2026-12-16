package bot

import (
	"time"

	"github.com/webnice/dic"
)

const (
	// Шаблон адреса методов API по умолчанию: токен, имя метода.
	defaultEndpointApi = "https://api.telegram.org/bot%s/%s"
	// Шаблон адреса файлов API по умолчанию: токен, путь файла.
	defaultEndpointFile = "https://api.telegram.org/file/bot%s/%s"
	// Шаблон повтора опроса обновлений после ошибки.
	tplLogRetryUpdates = "ошибка опроса обновлений, повтор через %s: %v."
	// Тайм-аут HTTP-запроса по умолчанию; превышает типовое время long polling.
	defaultHTTPTimeout = time.Second * 90
	// Максимальная задержка одной попытки при повторах сетевых ошибок.
	maximumRetryDelay = time.Second * 30
	// Имя параметра идентификатора чата в запросах.
	paramChatID = "chat_id"
	// Семейство протоколов IPv4.
	networkFamilyTcp4 = "tcp4"
	// Семейство протоколов IPv6.
	networkFamilyTcp6 = "tcp6"
)

// Код состояния HTTP «слишком много запросов» из справочника dic.
var statusTooManyRequests = int64(dic.Status().TooManyRequests.Code())
