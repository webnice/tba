package handlers

import (
	"context"

	"github.com/webnice/tba/v11/bot"
	"github.com/webnice/tba/v11/types"
)

// Размер очереди одного воркера обработки.
const workerQueueSize = 100

// Конфигурация запуска опроса.
type pollingConfiguration struct {
	// workers Число воркеров обработки; 1 — последовательная обработка.
	workers int
}

// PollingOption Функция настройки запуска опроса.
type PollingOption func(cfg *pollingConfiguration)

// WithWorkers Число воркеров обработки обновлений. Значение 1 (по умолчанию) —
// последовательная обработка с глобальным порядком; больше 1 — параллельная
// обработка с гарантией порядка в пределах одного чата.
func WithWorkers(n int) (ret PollingOption) {
	ret = func(cfg *pollingConfiguration) {
		if n > 0 {
			cfg.workers = n
		}
	}

	return
}

// StartPolling Запускает обработку обновлений поверх long polling и
// возвращает поток опроса; остановка — вызовом Stop потока. Обработка
// выполняется в заданном числе воркеров.
func (h *Handlers) StartPolling(req bot.GetUpdatesRequest, opt ...PollingOption) (ret *bot.UpdatesFlow) {
	var (
		cfg    pollingConfiguration
		cur    PollingOption
		flow   *bot.UpdatesFlow
		queues []chan *types.Update
		n      int
	)

	cfg.workers = 1
	for _, cur = range opt {
		cur(&cfg)
	}
	flow = h.api.Updates(req)
	if cfg.workers == 1 {
		// Последовательная обработка: один исполнитель по каналу потока.
		go h.runSequential(flow)
		return
	}
	// Параллельная обработка: шардирование по чату сохраняет порядок
	// обновлений одного чата в пределах одного воркера.
	queues = make([]chan *types.Update, cfg.workers)
	for n = range queues {
		queues[n] = make(chan *types.Update, workerQueueSize)
		go h.runWorker(queues[n])
	}
	go h.runSharded(flow, queues)

	return flow
}

// runSequential Последовательная обработка обновлений потока.
func (h *Handlers) runSequential(flow *bot.UpdatesFlow) {
	var (
		update *types.Update
	)

	for update = range flow.C {
		h.process(context.Background(), update)
	}
}

// runSharded Распределение обновлений потока по очередям воркеров.
func (h *Handlers) runSharded(flow *bot.UpdatesFlow, queues []chan *types.Update) {
	var (
		update *types.Update
		chatID int64
		n      int
	)

	for update = range flow.C {
		if chatID = chatIDOf(update); chatID != 0 {
			queues[chatID%int64(len(queues))] <- update
			continue
		}
		// Обновления без чата: по очереди по воркерам.
		queues[n%len(queues)] <- update
		n++
	}
	// Остановка потока: закрытие очередей и завершение воркеров.
	for n = range queues {
		close(queues[n])
	}
}

// runWorker Обработка очереди одного воркера.
func (h *Handlers) runWorker(queue chan *types.Update) {
	var (
		update *types.Update
	)

	for update = range queue {
		h.process(context.Background(), update)
	}
}
