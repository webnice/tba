package bot

import (
	"context"
	"testing"
	"time"

	"github.com/webnice/tba/v11/types"
)

// TestUpdatesFlow Получение обновлений long polling: смещение и тайм-аут по
// умолчанию, остановка по отмене контекста handle.
func TestUpdatesFlow(t *testing.T) {
	const (
		answerFirst  = `{"ok":true,"result":[{"update_id":5,"message":{"message_id":1,"date":1700000000,"chat":{"id":100,"type":"private"}}},{"update_id":6,"message":{"message_id":2,"date":1700000000,"chat":{"id":100,"type":"private"}}}]}`
		answerEmpty  = `{"ok":true,"result":[]}`
		tplWrong     = "параметр %q вызова %d: ожидалось %q, получено %q."
		tplFatalRead = "чтение обновления %d прервано: %v."
	)

	var (
		m      *mockServer
		api    *API
		ctx    context.Context
		cancel context.CancelFunc
		flow   *UpdatesFlow
		first  *types.Update
		second *types.Update
		ok     bool
	)

	m = newMockServer(answerFirst, answerEmpty)
	defer m.close()
	api = newMockClient(t, m)
	ctx, cancel = context.WithCancel(t.Context())
	flow = api.WithContext(ctx).Updates(GetUpdatesRequest{})
	// Получение двух обновлений очереди.
	if first, ok = <-flow.C; !ok {
		t.Fatalf(tplFatalRead, 1, "канал закрыт")
	}
	if first.UpdateID != 5 {
		t.Fatalf("первое обновление: ожидался update_id 5, получено %d.", first.UpdateID)
	}
	if second, ok = <-flow.C; !ok {
		t.Fatalf(tplFatalRead, 2, "канал закрыт")
	}
	if second.UpdateID != 6 {
		t.Fatalf("второе обновление: ожидался update_id 6, получено %d.", second.UpdateID)
	}
	// Ожидание второго вызова опроса: смещение и тайм-аут по умолчанию.
	waitRequests(t, m, 2)
	if got := m.getRequests()[1].Get("offset"); got != "7" {
		t.Errorf(tplWrong, "offset", 2, "7", got)
	}
	if got := m.getRequests()[0].Get("timeout"); got != "30" {
		t.Errorf(tplWrong, "timeout", 1, "30", got)
	}
	// Остановка потока по отмене контекста: канал закрывается.
	cancel()
	select {
	case _, ok = <-flow.C:
		if ok {
			t.Fatalf("канал не закрыт после отмены контекста.")
		}
	case <-time.After(time.Second * 5):
		t.Fatalf("канал не закрыт после отмены контекста: тайм-аут.")
	}
}

// Ожидание заданного числа зафиксированных запросов мока.
func waitRequests(t *testing.T, m *mockServer, n int) {
	t.Helper()

	const (
		tplWait = "ожидание %d запросов мока: тайм-аут, получено %d."
	)

	var (
		deadline = time.Now().Add(time.Second * 5)
	)

	for time.Now().Before(deadline) {
		if len(m.getRequests()) >= n {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf(tplWait, n, len(m.getRequests()))
}

// TestUpdatesFlowStop Остановка потока обновлений вызовом Stop.
func TestUpdatesFlowStop(t *testing.T) {
	var (
		m    *mockServer
		api  *API
		flow *UpdatesFlow
		ok   bool
	)

	m = newMockServer(`{"ok":true,"result":[]}`)
	defer m.close()
	api = newMockClient(t, m)
	flow = api.Updates(GetUpdatesRequest{})
	flow.Stop()
	flow.Stop()
	select {
	case _, ok = <-flow.C:
		if ok {
			t.Fatalf("канал не закрыт после Stop.")
		}
	case <-time.After(time.Second * 5):
		t.Fatalf("канал не закрыт после Stop: тайм-аут.")
	}
}
