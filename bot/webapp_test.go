package bot

import (
	"errors"
	"testing"

	"github.com/webnice/tba/v11/types"
)

// Эталонный вектор: подпись вычислена независимо через openssl dgst -sha256.
const (
	testWebAppToken = "1234567890:AAHdqTcvCH1vGWJxfSeofSAs0K5PALDsaw"
	testWebAppHash  = "605b66d43d09bc3ff94a5d59c070fa73c011c520d5be740ec9092152029e38b7"
	testWebAppQuery = "query_id=AAHdF6IQAAAAAN0XohDhrOrc&user=%7B%22id%22%3A279058397%2C%22first_name%22%3A%22Vladislav%22%2C%22last_name%22%3A%22Kibenko%22%2C%22username%22%3A%22kibenko%22%2C%22language_code%22%3A%22ru%22%7D&auth_date=1662771648"
)

// TestValidateWebAppData Проверка корректной и изменённой подписи Mini App.
func TestValidateWebAppData(t *testing.T) {
	const (
		tplValid   = "Корректная подпись Mini App отклонена."
		tplInvalid = "Некорректная подпись Mini App принята."
		tplErr     = "ValidateWebAppData() вернул ошибку: %v."
	)
	var (
		ok  bool
		err error
	)

	if ok, err = ValidateWebAppData(testWebAppToken, testWebAppQuery+"&hash="+testWebAppHash); err != nil || !ok {
		t.Fatalf(tplValid)
	}
	// Изменённый hash.
	if ok, err = ValidateWebAppData(testWebAppToken, testWebAppQuery+"&hash=00"+testWebAppHash[2:]); err != nil || ok {
		t.Fatalf(tplInvalid)
	}
	// Некорректный hex в hash.
	if ok, err = ValidateWebAppData(testWebAppToken, testWebAppQuery+"&hash=zz"); err != nil || ok {
		t.Fatalf(tplInvalid)
	}
	// Отсутствует hash.
	if ok, err = ValidateWebAppData(testWebAppToken, testWebAppQuery); err != nil || ok {
		t.Fatalf(tplInvalid)
	}
	// Другой токен бота.
	if ok, err = ValidateWebAppData("999:other", testWebAppQuery+"&hash="+testWebAppHash); err != nil || ok {
		t.Fatalf(tplInvalid)
	}
	// Повреждённый URL-кодированный параметр.
	if _, err = ValidateWebAppData(testWebAppToken, "%zz"); !errors.Is(err, catalog.WebAppDataDecode.Anchor()) {
		t.Fatalf(tplErr, err)
	}
}

// TestWebAppUser Разбор пользователя из данных Mini App.
func TestWebAppUser(t *testing.T) {
	const (
		tplErrUser = "WebAppUser() вернул ошибку: %v."
		tplUser    = "Пользователь Mini App: ожидался id=279058397 username=kibenko, получен %+v."
		tplMissing = "Ожидалась ошибка WebAppUserMissing."
		tplDecode  = "Ожидалась ошибка WebAppUserDecode."
	)
	var (
		user *types.User
		err  error
	)

	if user, err = WebAppUser(testWebAppQuery); err != nil {
		t.Fatalf(tplErrUser, err)
	}
	if user.ID != 279058397 || user.Username != "kibenko" || user.LanguageCode != "ru" {
		t.Fatalf(tplUser, user)
	}
	if _, err = WebAppUser("auth_date=1662771648"); !errors.Is(err, catalog.WebAppUserMissing.Anchor()) {
		t.Fatal(tplMissing)
	}
	if _, err = WebAppUser("user=%7Bbad"); !errors.Is(err, catalog.WebAppUserDecode.Anchor()) {
		t.Fatal(tplDecode)
	}
}
