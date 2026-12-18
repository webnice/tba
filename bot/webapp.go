package bot

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/url"
	"slices"
	"strings"

	"github.com/webnice/tba/v11/types"
)

// Ключ HMAC для вычисления секретного ключа проверки данных Mini App.
const webAppDataKey = "WebAppData"

// ValidateWebAppData Проверка подлинности данных, полученных от Mini App телеграм.
// https://core.telegram.org/bots/webapps#validating-data-received-via-the-web-app
// Возвращает (false, nil), если поле hash отсутствует или подпись не совпадает;
// (false, err) — если строка initData не является корректной URL-кодированной строкой.
// Сравнение подписи выполняется в постоянном времени.
func ValidateWebAppData(token, telegramInitData string) (ret bool, err error) {
	var (
		values url.Values
		secret []byte
		mac    []byte
		actual []byte
		pairs  []string
		key    string
		list   []string
	)

	if values, err = url.ParseQuery(telegramInitData); err != nil {
		err = catalog.WebAppDataDecode.Bind(err)
		return
	}
	if values.Get("hash") == "" {
		return
	}
	pairs = make([]string, 0, len(values))
	for key, list = range values {
		if key == "hash" || len(list) == 0 {
			continue
		}
		pairs = append(pairs, key+"="+list[0])
	}
	slices.Sort(pairs)
	secret = hmacSHA256([]byte(webAppDataKey), []byte(token))
	mac = hmacSHA256(secret, []byte(strings.Join(pairs, "\n")))
	if actual, err = hex.DecodeString(values.Get("hash")); err != nil {
		err = nil
		return
	}
	ret = hmac.Equal(actual, mac)

	return
}

// WebAppUser Извлечение объекта пользователя из данных Mini App телеграм.
// Перед использованием данных вызывающий код обязан проверить подпись через ValidateWebAppData.
func WebAppUser(telegramInitData string) (ret *types.User, err error) {
	var (
		values url.Values
		raw    string
	)

	if values, err = url.ParseQuery(telegramInitData); err != nil {
		err = catalog.WebAppDataDecode.Bind(err)
		return
	}
	if raw = values.Get("user"); raw == "" {
		err = catalog.WebAppUserMissing.Bind()
		return
	}
	ret = new(types.User)
	if err = json.Unmarshal([]byte(raw), ret); err != nil {
		ret = nil
		err = catalog.WebAppUserDecode.Bind(err)
	}

	return
}

// Вычисление HMAC-SHA256.
func hmacSHA256(key, message []byte) (ret []byte) {
	h := hmac.New(sha256.New, key)
	_, _ = h.Write(message)

	return h.Sum(nil)
}
