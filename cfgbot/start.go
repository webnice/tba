package cfgbot

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/webnice/tba/v11"
	"github.com/webnice/tba/v11/bot"
	"github.com/webnice/tba/v11/handlers"
	"github.com/webnice/tba/v11/types"
)

// Start Инициализация и запуск фоновых потоков телеграм бота.
// После авторизации и настройки способа получения обновлений запускает
// фоновые потоки и возвращает управление. Остановка потоков выполняется
// отменой контекста ctx.
func (b *impl) Start(ctx context.Context, cfg *Configuration) (err error) {
	const (
		msgInfo      = "Телеграм бот авторизован под псевдонимом %q."
		msgWait      = "Ожидание до 10 минут."
		errLoggedOut = "Logged out"
		infProxy     = "Настроена связь с telegram.org с использованием прокси: %s."
		infNetwork   = "Настроена связь с telegram.org с использованием сети: %s."
	)
	var (
		opts   []bot.Option
		api    *bot.API
		hnd    *handlers.Handlers
		mws    []handlers.MiddlewareFunc
		setup  []func(*handlers.Handlers)
		me     types.BotFullInfo
		timer  *time.Timer
		fn     func(*handlers.Handlers)
		onDone chan struct{}
		end    bool
		n      int
	)

	if cfg == nil {
		err = b.Errors().ConfigNil.Bind()
		return
	}
	opts = cfg.Options()
	if b.httpClient != nil {
		opts = append(opts, bot.WithHTTPClient(b.httpClient))
	}
	if api, err = tba.NewBot(cfg.Token, opts...); err != nil {
		return
	}
	if cfg.Proxy != "" {
		b.log.Infof(infProxy, cfg.Proxy)
	}
	if cfg.NetworkFamily != "" {
		b.log.Infof(infNetwork, cfg.NetworkFamily)
	}
	hnd = handlers.New(api, handlers.WithErrorHandler(b.handlerError))
	b.mux.Lock()
	mws = append(mws, b.middlewares...)
	setup = append(setup, b.setup...)
	b.api, b.hnd, b.botCfg, b.botReady = api, hnd, cfg, false
	b.mux.Unlock()
	hnd.Use(mws...)
	for n = range setup {
		fn = setup[n]
		fn(hnd)
	}
	// Авторизация бота с ожиданием снятия блокировки Logged out.
	for !end {
		me, err = api.WithContext(ctx).GetMe()
		switch {
		case err == nil:
			end = true
		case strings.EqualFold(err.Error(), errLoggedOut):
			b.log.Noticef("%s", msgWait)
			timer = time.NewTimer(time.Minute)
			select {
			case <-ctx.Done():
				timer.Stop()
				err = ctx.Err()
				return
			case <-timer.C:
			}
		default:
			return
		}
	}
	b.mux.Lock()
	b.botUser = me
	b.mux.Unlock()
	b.log.Infof(msgInfo, me.Username)
	// Подготовка способа получения обновлений от сервера телеграм.
	switch cfg.Webhook {
	case "":
		_ = b.deleteWebhook()
		onDone = make(chan struct{})
		go b.goRequestUpdate(ctx, onDone)
		<-onDone
		close(onDone)
	case "-":
		// Данные от серверов телеграм не запрашиваются и не принимаются, бот может только отправлять сообщения.
	default:
		if err = b.registerWebhook(); err != nil {
			return
		}
	}
	onDone = make(chan struct{})
	go b.goNewTelegramMessage(ctx, onDone)
	<-onDone
	close(onDone)
	b.mux.Lock()
	b.botReady = true
	b.mux.Unlock()

	return
}

// LogOut Выполнение процедуры завершения работы телеграм бота и обработки флага выхода с сервера.
func (b *impl) LogOut() (err error) {
	const (
		errRemove  = "Удаление файла-флага прервано ошибкой: %s."
		logCommand = "Выполнение команды «LogOut» для телеграм бота."
		logOk      = "Команда «LogOut» успешно выполнена."
	)
	var (
		api *bot.API
		cfg *Configuration
		fi  os.FileInfo
	)

	b.mux.RLock()
	api, cfg = b.api, b.botCfg
	b.mux.RUnlock()
	if api == nil || cfg == nil {
		return
	}
	if err = b.deleteWebhook(); err != nil {
		b.log.Warningf("%s", err.Error())
	}
	// Выполнение алгоритма обработки файла-флага.
	if fi, err = os.Stat(cfg.LogoutFlagFile); err != nil {
		err = nil
		return
	}
	if fi.IsDir() {
		return
	}
	if err = os.Remove(cfg.LogoutFlagFile); err != nil {
		b.log.Warningf(errRemove, err)
		err = nil
		return
	}
	// Файл-флаг был и успешно удалён, выполнение команды LogOut.
	b.log.Noticef("%s", logCommand)
	if err = api.LogOut(); err != nil {
		return
	}
	b.log.Noticef("%s", logOk)

	return
}

// Отмена настройки телеграм сервера, заставляющего сервер присылать вебхуки с сообщениями для бота.
func (b *impl) deleteWebhook() (err error) {
	const infDeleteWebhook = "Удаление вебхука %q телеграм бота %q."
	var (
		api         *bot.API
		botUser     types.BotFullInfo
		webhookInfo types.WebhookInfo
	)

	b.mux.RLock()
	api, botUser = b.api, b.botUser
	b.mux.RUnlock()
	if webhookInfo, err = api.GetWebhookInfo(); err != nil {
		err = b.Errors().GetWebhookInfo.Bind(err)
		return
	}
	if webhookInfo.URL == "" {
		return
	}
	b.log.Infof(infDeleteWebhook, webhookInfo.URL, botUser.Username)
	err = api.DeleteWebhook(bot.DeleteWebhookRequest{})

	return
}

// Создание URI адреса получения вебхука от сервера телеграм.
func (b *impl) webhookURL() (ret *url.URL, err error) {
	const tplWebhookURI = "%s/%x"
	var (
		cfg *Configuration
		sum [sha256.Size]byte
	)

	b.mux.RLock()
	cfg = b.botCfg
	b.mux.RUnlock()
	sum = sha256.Sum256([]byte(cfg.Token))
	ret, err = url.Parse(fmt.Sprintf(tplWebhookURI, cfg.Webhook, sum[:]))

	return
}

// Регистрация телеграм бота в режиме получения сообщений через вебхук от сервера телеграм.
func (b *impl) registerWebhook() (err error) {
	const infSetWebhook = "Регистрация вебхука %q телеграм бота %q."
	var (
		api     *bot.API
		botUser types.BotFullInfo
		uri     *url.URL
	)

	b.mux.RLock()
	api, botUser = b.api, b.botUser
	b.mux.RUnlock()
	if uri, err = b.webhookURL(); err != nil {
		return
	}
	b.log.Infof(infSetWebhook, uri.String(), botUser.Username)
	err = api.SetWebhook(bot.SetWebhookRequest{
		URL:            uri.String(),
		AllowedUpdates: defaultAllowedUpdates(),
	})
	if err != nil {
		err = b.Errors().WebhookRegistration.Bind(uri.String(), err)
	}

	return
}

// Обработчик ошибок и паник диспетчера событий.
func (b *impl) handlerError(_ handlers.Context, err error) {
	b.log.Errorf("%s", err.Error())
}
