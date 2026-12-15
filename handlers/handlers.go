package handlers

import (
	"github.com/webnice/tba/v11/types"
)

// Source Источник обновлений диспетчера: реализуется клиентами Bot API и Client API.
type Source interface {
	// Updates возвращает канал обновлений источника; канал закрывается при остановке источника.
	Updates() <-chan *types.Update
}

// Handlers Диспетчер событий.
type Handlers struct {
	// Источник обновлений.
	src Source
}

// New Создаёт диспетчер событий.
func New(src Source) (hnd *Handlers) {
	hnd = &Handlers{
		src: src,
	}
	return
}
