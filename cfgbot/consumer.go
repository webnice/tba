package cfgbot

import (
	"context"

	"github.com/webnice/tba/v11"
	"github.com/webnice/tba/v11/bot"
	"github.com/webnice/tba/v11/handlers"
	"github.com/webnice/tba/v11/types"
)

// Process Передача внешне принятого обновления в обработку.
func (b *impl) Process(update *types.Update) {
	b.ProcessContext(context.Background(), update)
}

// ProcessContext Передача внешне принятого обновления в обработку с контекстом.
func (b *impl) ProcessContext(ctx context.Context, update *types.Update) {
	if update == nil {
		return
	}
	select {
	case b.msgInp <- update:
	case <-ctx.Done():
	}
}

// Поток получения обновлений от телеграм сервера через периодический опрос.
func (b *impl) goRequestUpdate(ctx context.Context, onDone chan<- struct{}) {
	var (
		api  *bot.API
		flow *bot.UpdatesFlow
		upd  *types.Update
		ok   bool
	)

	b.mux.RLock()
	api = b.api
	b.mux.RUnlock()
	flow = api.WithContext(ctx).Updates(bot.GetUpdatesRequest{
		AllowedUpdates: defaultAllowedUpdates(),
		Timeout:        tba.Ref(int64(getUpdatesRequestTimeout)),
	})
	defer flow.Stop()
	onDone <- struct{}{}
	for {
		select {
		case <-ctx.Done():
			return
		case upd, ok = <-flow.C:
			if !ok {
				return
			}
			// Передача полученного обновления в общий канал обработки.
			select {
			case b.msgInp <- upd:
			case <-ctx.Done():
				return
			}
		}
	}
}

// Поток разбора обновлений от телеграм сервера.
// Обновления поступают двумя путями: из опроса сервера телеграм и из внешнего источника (шины данных, webhook).
func (b *impl) goNewTelegramMessage(ctx context.Context, onDone chan<- struct{}) {
	var (
		hnd *handlers.Handlers
		upd *types.Update
	)

	b.mux.RLock()
	hnd = b.hnd
	b.mux.RUnlock()
	onDone <- struct{}{}
	for {
		select {
		case <-ctx.Done():
			return
		case upd = <-b.msgInp:
			// Единая точка входа всех обновлений; каждое обновление обрабатывается в отдельном потоке.
			go hnd.ProcessContext(ctx, upd)
		}
	}
}
