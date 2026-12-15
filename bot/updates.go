package bot

import (
	"context"
	"sync"
	"time"

	"github.com/webnice/tba/v11/types"
)

// Параметры потока обновлений.
const (
	// Размер буфера канала обновлений.
	updatesBufferSize = 100
	// Пауза повтора опроса после ошибки вызова getUpdates.
	updatesRetryTimeout = time.Second * 3
	// Таймаут long polling по умолчанию, если в запросе не указан.
	defaultUpdatesTimeout = int64(30)
)

// UpdatesFlow Поток входящих обновлений long polling. Канал C закрывается при
// остановке потока. Остановка выполняется вызовом Stop либо отменой контекста
// связанного handle: api.WithContext(ctx).Updates(...).
type UpdatesFlow struct {
	// C Канал входящих обновлений.
	C <-chan *types.Update

	// ctx Контекст выполнения потока; nil заменяется на context.Background().
	ctx context.Context
	// stop Отмена контекста потока.
	stop context.CancelFunc
	// once Защита идемпотентности остановки.
	once sync.Once
}

// Updates Запускает long polling обновлений и возвращает поток. Параметр
// Timeout запроса, если не указан, принимает значение по умолчанию 30 секунд.
func (api *API) Updates(req GetUpdatesRequest) (ret *UpdatesFlow) {
	var (
		base    context.Context
		ctx     context.Context
		stop    context.CancelFunc
		ch      chan *types.Update
		timeout int64
	)

	if base = api.ctx; base == nil {
		base = context.Background()
	}
	ctx, stop = context.WithCancel(base)
	ch = make(chan *types.Update, updatesBufferSize)
	ret = &UpdatesFlow{C: ch, ctx: ctx, stop: stop}
	if req.Timeout == nil {
		timeout = defaultUpdatesTimeout
		req.Timeout = &timeout
	}
	// Запуск цикла опроса.
	go ret.run(api, req, ch)

	return
}

// Stop Остановка потока обновлений и закрытие канала; безопасен для
// повторного вызова.
func (f *UpdatesFlow) Stop() {
	f.once.Do(f.stop)
}

// run Цикл long polling: вызов getUpdates с нарастающим смещением и передача
// обновлений в канал.
func (f *UpdatesFlow) run(api *API, req GetUpdatesRequest, ch chan *types.Update) {
	var (
		updates []types.Update
		offset  int64
		off32   int32
		err     error
	)

	defer close(ch)
	defer f.stop()
	for {
		// Проверка остановки перед очередным опросом.
		select {
		case <-f.ctx.Done():
			return
		default:
		}
		// Подготовка запроса со смещением.
		off32 = int32(offset)
		req.Offset = &off32
		if updates, err = api.WithContext(f.ctx).GetUpdates(req); err != nil {
			if f.ctx.Err() != nil {
				return
			}
			api.logf(tplLogRetryUpdates, updatesRetryTimeout, err)
			if err = sleepContext(f.ctx, updatesRetryTimeout); err != nil {
				return
			}
			continue
		}
		// Передача обновлений с фиксацией смещения.
		for _, upd := range updates {
			if upd.UpdateID >= offset {
				offset = upd.UpdateID + 1
			}
			select {
			case ch <- &upd:
			case <-f.ctx.Done():
				return
			}
		}
	}
}
