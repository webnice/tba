package cfgbot

import (
	"reflect"
	"testing"

	"github.com/webnice/tba/v11/bot"
)

// TestConfigurationOptions Преобразование конфигурации в опции клиента Bot API.
func TestConfigurationOptions(t *testing.T) {
	const (
		tplNew   = "bot.New() вернул неожиданную ошибку: %v."
		tplNoErr = "bot.New() не вернул ожидаемую ошибку для %s."
		tplLen   = "Количество опций: ожидалось %d, получено %d."
		errProxy = "некорректный прокси"
		errNet   = "некорректное семейство протоколов"
	)
	var (
		err error
	)

	if _, err = bot.New("TOKEN", (*Configuration)(nil).Options()...); err != nil {
		t.Fatalf(tplNew, err)
	}
	if cfg := (&Configuration{}).Options(); len(cfg) != 0 {
		t.Fatalf(tplLen, 0, len(cfg))
	}
	cfg := &Configuration{
		UriApi:        "https://tg.example.com/bot%s/%s",
		Proxy:         "socks5://127.0.0.1:1080",
		NetworkFamily: "tcp4",
	}
	if _, err = bot.New("TOKEN", cfg.Options()...); err != nil {
		t.Fatalf(tplNew, err)
	}
	if _, err = bot.New("TOKEN", (&Configuration{Proxy: "://bad"}).Options()...); err == nil {
		t.Fatalf(tplNoErr, errProxy)
	}
	if _, err = bot.New("TOKEN", (&Configuration{NetworkFamily: "tcp5"}).Options()...); err == nil {
		t.Fatalf(tplNoErr, errNet)
	}
}

// TestConfigurationFields Состав полей и YAML-тегов конфигурации.
func TestConfigurationFields(t *testing.T) {
	const (
		tplMissing = "Отсутствует поле с YAML-тегом %q."
		tplRemoved = "Поле %q должно быть удалено из конфигурации."
	)
	var (
		rt   = reflect.TypeFor[Configuration]()
		tags = map[string]bool{
			"UriApi":         false,
			"UriFile":        false,
			"LogoutFlagFile": false,
			"Token":          false,
			"Webhook":        false,
			"MiniAppUri":     false,
			"NetworkFamily":  false,
			"Proxy":          false,
		}
		n   int
		tag string
		ok  bool
	)

	for n = 0; n < rt.NumField(); n++ {
		tag = rt.Field(n).Tag.Get("yaml")
		if tag == "DoNotContactUsers" {
			t.Fatalf(tplRemoved, tag)
		}
		if _, ok = tags[tag]; ok {
			tags[tag] = true
		}
	}
	for tag, ok = range tags {
		if !ok {
			t.Errorf(tplMissing, tag)
		}
	}
}

// TestConfigurationWebAppScriptURL Адрес скрипта Mini App при работе через шлюз и без него.
func TestConfigurationWebAppScriptURL(t *testing.T) {
	const tplWrong = "WebAppScriptURL(%q): ожидался %q, получен %q."
	var (
		cfg *Configuration
		got string
	)

	if got = cfg.WebAppScriptURL(); got != DefaultWebAppScriptURL {
		t.Fatalf(tplWrong, "<nil>", DefaultWebAppScriptURL, got)
	}
	for _, tc := range []struct {
		uriAPI string
		want   string
	}{
		{uriAPI: "", want: DefaultWebAppScriptURL},
		{uriAPI: "https://tgateway.example.com/bot%s/%s", want: "https://tgateway.example.com/js/telegram-web-app.js"},
		{uriAPI: "https://tg0.example.com:8443/custom/bot%s/%s", want: "https://tg0.example.com:8443/js/telegram-web-app.js"},
		{uriAPI: "http://127.0.0.1:8081/bot%s/%s", want: "http://127.0.0.1:8081/js/telegram-web-app.js"},
		{uriAPI: "://invalid", want: DefaultWebAppScriptURL},
	} {
		cfg = &Configuration{UriApi: tc.uriAPI}
		if got = cfg.WebAppScriptURL(); got != tc.want {
			t.Errorf(tplWrong, tc.uriAPI, tc.want, got)
		}
	}
}
