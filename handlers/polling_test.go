package handlers

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/webnice/tba/v11/bot"
	"github.com/webnice/tba/v11/types"
)

// TestStartPollingSequential Проверяет последовательный опрос (WithWorkers(1) и значение <= 0).
func TestStartPollingSequential(t *testing.T) {
	const (
		tplFatalNew = "bot.New() вернул ошибку: %v."
		tplTimeout  = "Опрос не обработал обновления за отведённое время."
		tplWrongCnt = "Обработано обновлений: ожидалось 3, получено %d."
	)

	var (
		srv   *httptest.Server
		api   *bot.API
		hnd   *Handlers
		flow  *bot.UpdatesFlow
		mu    sync.Mutex
		seen  []int64
		polls int
		err   error
	)

	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		polls++
		first := polls == 1
		mu.Unlock()
		if !first {
			_, _ = w.Write([]byte(`{"ok":true,"result":[]}`))
			return
		}
		_, _ = w.Write([]byte(`{"ok":true,"result":[{"update_id":1,"message":{"message_id":1,"date":1700000000,"chat":{"id":100,"type":"private"},"text":"a"}},{"update_id":2,"message":{"message_id":2,"date":1700000000,"chat":{"id":100,"type":"private"},"text":"b"}},{"update_id":3,"poll":{"id":"p","question":"q","options":[],"total_voter_count":0,"is_closed":false,"is_anonymous":true,"type":"regular","allows_multiple_answers":false}}]}`))
	}))
	defer srv.Close()
	if api, err = bot.New("TOKEN", bot.WithEndpoint(srv.URL+"/bot%s/%s", srv.URL+"/file/bot%s/%s")); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	hnd = New(api)
	hnd.MessageText(func(ctx BotContext, m *types.Message) error {
		mu.Lock()
		seen = append(seen, ctx.Update().UpdateID)
		mu.Unlock()

		return nil
	})
	hnd.Poll(func(ctx BotContext, p *types.Poll) error {
		mu.Lock()
		seen = append(seen, ctx.Update().UpdateID)
		mu.Unlock()

		return nil
	})
	// WithWorkers(0) игнорируется и оставляет последовательный режим.
	flow = hnd.StartPolling(bot.GetUpdatesRequest{}, WithWorkers(0))
	waitSeen(t, &mu, &seen, 3)
	flow.Stop()
	for range flow.C {
	}
	if len(seen) != 3 || seen[0] != 1 || seen[1] != 2 || seen[2] != 3 {
		t.Errorf(tplWrongCnt, len(seen))
	}
}

// TestStartPollingSharded Проверяет параллельную обработку с сохранением порядка внутри чата.
func TestStartPollingSharded(t *testing.T) {
	const (
		totalUpdates = 40
		tplFatalNew  = "bot.New() вернул ошибку: %v."
		tplOrder     = "Порядок обновлений чата %d нарушен: %v."
	)

	var (
		items []string
		srv   *httptest.Server
		api   *bot.API
		hnd   *Handlers
		flow  *bot.UpdatesFlow
		mu    sync.Mutex
		byCat = map[int64][]int64{}
		total int
		polls int
		err   error
	)

	// Чередуем чаты 100, 200 и обновления без чата.
	items = make([]string, 0, totalUpdates)
	for i := range totalUpdates {
		switch i % 4 {
		case 0, 1:
			items = append(items, fmt.Sprintf(`{"update_id":%d,"message":{"message_id":%d,"date":1700000000,"chat":{"id":100,"type":"private"},"from":{"id":1,"is_bot":false,"first_name":"u"},"text":"x"}}`, i+1, i+1))
		case 2:
			items = append(items, fmt.Sprintf(`{"update_id":%d,"message":{"message_id":%d,"date":1700000000,"chat":{"id":200,"type":"private"},"from":{"id":2,"is_bot":false,"first_name":"u"},"text":"y"}}`, i+1, i+1))
		case 3:
			items = append(items, fmt.Sprintf(`{"update_id":%d,"poll":{"id":"p","question":"q","options":[],"total_voter_count":0,"is_closed":false,"is_anonymous":true,"type":"regular","allows_multiple_answers":false}}`, i+1))
		}
	}
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		polls++
		first := polls == 1
		mu.Unlock()
		if !first {
			_, _ = w.Write([]byte(`{"ok":true,"result":[]}`))
			return
		}
		_, _ = w.Write([]byte(`{"ok":true,"result":[` + strings.Join(items, ",") + `]}`))
	}))
	defer srv.Close()
	if api, err = bot.New("TOKEN", bot.WithEndpoint(srv.URL+"/bot%s/%s", srv.URL+"/file/bot%s/%s")); err != nil {
		t.Fatalf(tplFatalNew, err)
	}
	hnd = New(api)
	record := func(ctx BotContext) error {
		mu.Lock()
		defer mu.Unlock()
		id := ctx.Update().UpdateID
		byCat[ctx.ChatID()] = append(byCat[ctx.ChatID()], id)
		total++

		return nil
	}
	hnd.MessageText(func(ctx BotContext, m *types.Message) error { return record(ctx) })
	hnd.Poll(func(ctx BotContext, p *types.Poll) error { return record(ctx) })
	flow = hnd.StartPolling(bot.GetUpdatesRequest{}, WithWorkers(4))
	waitCount(t, &mu, &total, totalUpdates)
	flow.Stop()
	for range flow.C {
	}
	// Порядок строго возрастающий внутри каждого чата; обновления без чата распределяются по воркерам.
	mu.Lock()
	defer mu.Unlock()
	for chatID, ids := range byCat {
		if chatID == 0 {
			continue
		}
		for n := 1; n < len(ids); n++ {
			if ids[n] <= ids[n-1] {
				t.Errorf(tplOrder, chatID, ids)
				break
			}
		}
	}
	if len(byCat[0]) != totalUpdates/4 {
		t.Errorf("Обновлений без чата: ожидалось %d, получено %d.", totalUpdates/4, len(byCat[0]))
	}
}

// Ожидание накопления заданного числа обработанных элементов.
func waitSeen[T any](t *testing.T, mu *sync.Mutex, items *[]T, want int) {
	t.Helper()

	const tplTimeout = "Ожидание %d обработанных обновлений: тайм-аут, получено %d."

	var (
		deadline = time.Now().Add(time.Second * 5)
		got      int
	)

	for time.Now().Before(deadline) {
		mu.Lock()
		got = len(*items)
		mu.Unlock()
		if got >= want {
			return
		}
		time.Sleep(time.Millisecond * 5)
	}
	t.Fatalf(tplTimeout, want, got)
}

// Ожидание достижения счётчиком заданного значения.
func waitCount(t *testing.T, mu *sync.Mutex, counter *int, want int) {
	t.Helper()

	const tplTimeout = "Ожидание счётчика %d: тайм-аут, получено %d."

	var (
		deadline = time.Now().Add(time.Second * 5)
		got      int
	)

	for time.Now().Before(deadline) {
		mu.Lock()
		got = *counter
		mu.Unlock()
		if got >= want {
			return
		}
		time.Sleep(time.Millisecond * 5)
	}
	t.Fatalf(tplTimeout, want, got)
}
