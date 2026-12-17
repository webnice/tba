package bot

import (
	"context"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/webnice/tba/v11/types"
)

// Мок HTTP-сервера Bot API: фиксирует параметры запросов и отдаёт
// ответы по очереди из очереди.
type mockServer struct {
	srv         *httptest.Server
	mux         sync.RWMutex
	requests    []url.Values
	methods     []string
	contentType []string
	parts       []map[string]string
	files       []map[string][]byte
	answers     []string
}

// Создание мок-сервера с заданной очередью ответов.
func newMockServer(answers ...string) (ret *mockServer) {
	ret = &mockServer{answers: answers}
	ret.srv = httptest.NewServer(http.HandlerFunc(ret.handler))

	return
}

// Обработчик мок-сервера: сохраняет параметры и выдаёт очередной ответ.
func (m *mockServer) handler(w http.ResponseWriter, r *http.Request) {
	var (
		err    error
		method string
	)

	m.mux.Lock()
	defer m.mux.Unlock()
	method, _ = strings.CutPrefix(r.URL.Path, "/botTOKEN/")
	m.methods = append(m.methods, method)
	// Разбор тела: multipart-части либо параметры формы.
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
		if err = m.readMultipart(r); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	} else {
		if err = r.ParseForm(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		m.requests = append(m.requests, r.PostForm)
	}
	if len(m.answers) == 0 {
		_, _ = w.Write([]byte(`{"ok":true,"result":true}`))
		return
	}
	_, _ = w.Write([]byte(m.answers[0]))
	if len(m.answers) > 1 {
		m.answers = m.answers[1:]
	}
}

// Сохранение частей multipart-запроса: текстовые части и файлы.
func (m *mockServer) readMultipart(r *http.Request) (err error) {
	var (
		reader *multipart.Reader
		part   *multipart.Part
		data   []byte
		values map[string]string
		files  map[string][]byte
	)

	if reader, err = r.MultipartReader(); err != nil {
		return
	}
	m.contentType = append(m.contentType, r.Header.Get("Content-Type"))
	values, files = make(map[string]string), make(map[string][]byte)
	for {
		if part, err = reader.NextPart(); err == io.EOF {
			err = nil
			break
		}
		if err != nil {
			return
		}
		if data, err = io.ReadAll(part); err != nil {
			return
		}
		if part.FileName() != "" {
			files[part.FormName()] = data
			continue
		}
		values[part.FormName()] = string(data)
	}
	m.parts = append(m.parts, values)
	m.files = append(m.files, files)

	return
}

// getRequests Копия журнала параметров запросов.
func (m *mockServer) getRequests() (ret []url.Values) {
	m.mux.RLock()
	ret = append(ret, m.requests...)
	m.mux.RUnlock()

	return
}

// getMethods Копия журнала имён методов запросов.
func (m *mockServer) getMethods() (ret []string) {
	m.mux.RLock()
	ret = append(ret, m.methods...)
	m.mux.RUnlock()

	return
}

// getContentTypes Копия журнала заголовков Content-Type.
func (m *mockServer) getContentTypes() (ret []string) {
	m.mux.RLock()
	ret = append(ret, m.contentType...)
	m.mux.RUnlock()

	return
}

// getParts Копия журнала текстовых частей multipart.
func (m *mockServer) getParts() (ret []map[string]string) {
	m.mux.RLock()
	ret = append(ret, m.parts...)
	m.mux.RUnlock()

	return
}

// getFiles Копия журнала файловых частей multipart.
func (m *mockServer) getFiles() (ret []map[string][]byte) {
	m.mux.RLock()
	ret = append(ret, m.files...)
	m.mux.RUnlock()

	return
}

// Остановка мок-сервера.
func (m *mockServer) close() { m.srv.Close() }

// Шаблон адреса методов мок-сервера.
func (m *mockServer) endpoint() (ret string) { return m.srv.URL + "/bot%s/%s" }

// Создание клиента Bot API поверх мок-сервера.
func newMockClient(t *testing.T, m *mockServer, opt ...Option) (ret *API) {
	const tplFatalNew = "New() вернул неожиданную ошибку: %v."

	var (
		err error
		all []Option
	)

	all = append([]Option{WithEndpoint(m.endpoint(), m.endpoint())}, opt...)
	if ret, err = New("TOKEN", all...); err != nil {
		t.Fatalf(tplFatalNew, err)
	}

	return
}

// TestAPIOptionConflict Конфликт полной замены HTTP-клиента с настройкой транспорта.
func TestAPIOptionConflict(t *testing.T) {
	const tplExpectedError = "New() не вернул ошибку конфликта опций."

	var (
		err error
	)

	if _, err = New("TOKEN", WithHTTPClient(&http.Client{}), WithProxy("socks5://203.0.113.10:1080")); err == nil {
		t.Errorf("%s", tplExpectedError)
	}
	if _, err = New("TOKEN", WithHTTPClient(&http.Client{}), WithNetworkFamily(networkFamilyTCP4)); err == nil {
		t.Errorf("%s", tplExpectedError)
	}
}

// TestAPIOptionInvalid Некорректные значения опций конфигурации.
func TestAPIOptionInvalid(t *testing.T) {
	const tplExpectedError = "New() не вернул ошибку некорректной опции %q."

	var (
		err error
	)

	if _, err = New("TOKEN", WithNetworkFamily("tcp5")); err == nil {
		t.Errorf(tplExpectedError, "WithNetworkFamily")
	}
	if _, err = New("TOKEN", WithRetry(0, time.Second)); err == nil {
		t.Errorf(tplExpectedError, "WithRetry attempts")
	}
	if _, err = New("TOKEN", WithRetry(1, 0)); err == nil {
		t.Errorf(tplExpectedError, "WithRetry base")
	}
}

// TestAPISendMessageSuccess Успешная отправка сообщения: параметры и результат.
func TestAPISendMessageSuccess(t *testing.T) {
	const answer = `{"ok":true,"result":{"message_id":42,"date":1700000000,"chat":{"id":100,"type":"private"},"from":{"id":1,"is_bot":true,"first_name":"b"}}}`

	var (
		m   *mockServer
		api *API
		msg types.Message
		err error
		cid = types.ChatID{ID: 100}
	)

	m = newMockServer(answer)
	defer m.close()
	api = newMockClient(t, m)
	if msg, err = api.SendMessage(SendMessageRequest{ChatID: &cid, Text: "привет"}); err != nil {
		t.Fatalf("SendMessage() вернул ошибку: %v.", err)
	}
	// Проверка результата и переданных параметров.
	if msg.MessageID != 42 {
		t.Errorf("неожиданный message_id: %d.", msg.MessageID)
	}
	if got := m.getRequests()[0].Get("chat_id"); got != "100" {
		t.Errorf("параметр chat_id: ожидалось 100, получено %q.", got)
	}
	if got := m.getRequests()[0].Get("text"); got != "привет" {
		t.Errorf("параметр text: получено %q.", got)
	}
	if got := m.getMethods()[0]; got != "sendMessage" {
		t.Errorf("вызван метод: получено %q.", got)
	}
}

// TestAPISendMessageValidation Валидация запроса до HTTP-вызова.
func TestAPISendMessageValidation(t *testing.T) {
	const tplExpectedError = "SendMessage() без текста не вернул ошибку валидации."

	var (
		m   *mockServer
		api *API
		err error
	)

	m = newMockServer()
	defer m.close()
	api = newMockClient(t, m)
	if _, err = api.SendMessage(SendMessageRequest{}); err == nil {
		t.Fatalf("%s", tplExpectedError)
	}
	if len(m.getRequests()) != 0 {
		t.Fatalf("HTTP-вызов выполнен при отклонённой валидации.")
	}
}

// TestAPIError Обработка ошибки Bot API: код, описание, сравнение через errors.Is.
func TestAPIError(t *testing.T) {
	const (
		answer = `{"ok":false,"error_code":400,"description":"bad request: chat not found","parameters":{"migrate_to_chat_id":200}}`
	)

	var (
		m      *mockServer
		api    *API
		err    error
		apiErr *Error
		cid    = types.ChatID{ID: 100}
	)

	m = newMockServer(answer)
	defer m.close()
	api = newMockClient(t, m)
	_, err = api.SendMessage(SendMessageRequest{ChatID: &cid, Text: "x"})
	if err == nil {
		t.Fatalf("SendMessage() не вернул ошибку API.")
	}
	if !errors.As(err, &apiErr) {
		t.Fatalf("ошибка не является *bot.Error: %v.", err)
	}
	if apiErr.Code != 400 || apiErr.Parameters.MigrateToChatID != 200 {
		t.Errorf("неожиданные поля ошибки: %+v.", apiErr)
	}
	if !errors.Is(err, Errors().ChatMigrated.Anchor()) {
		t.Errorf("ошибка не сравнивается с якорем ChatMigrated.")
	}
}

// TestAPIFloodRetry Ожидание и повтор вызова при превышении лимита частоты.
func TestAPIFloodRetry(t *testing.T) {
	const (
		answer429 = `{"ok":false,"error_code":429,"description":"Too Many Requests: retry after 1","parameters":{"retry_after":1}}`
		answerOK  = `{"ok":true,"result":{"message_id":1,"date":1700000000,"chat":{"id":100,"type":"private"}}}`
	)

	var (
		m   *mockServer
		api *API
		err error
		cid = types.ChatID{ID: 100}
	)

	m = newMockServer(answer429, answerOK)
	defer m.close()
	api = newMockClient(t, m)
	if _, err = api.SendMessage(SendMessageRequest{ChatID: &cid, Text: "x"}); err != nil {
		t.Fatalf("SendMessage() после повтора вернул ошибку: %v.", err)
	}
	if len(m.getMethods()) != 2 {
		t.Fatalf("ожидалось два вызова API, получено %d.", len(m.getMethods()))
	}
}

// TestAPIFloodRetryDisabled Отключенный повтор при превышении лимита.
func TestAPIFloodRetryDisabled(t *testing.T) {
	const answer429 = `{"ok":false,"error_code":429,"description":"Too Many Requests","parameters":{"retry_after":10}}`

	var (
		m   *mockServer
		api *API
		err error
		cid = types.ChatID{ID: 100}
	)

	m = newMockServer(answer429)
	defer m.close()
	api = newMockClient(t, m, WithFloodRetry(false))
	if _, err = api.SendMessage(SendMessageRequest{ChatID: &cid, Text: "x"}); err == nil {
		t.Fatalf("SendMessage() не вернул ошибку 429.")
	}
	if !errors.Is(err, Errors().FloodWait.Anchor()) {
		t.Errorf("ошибка 429 не сравнивается с якорем FloodWait.")
	}
	if len(m.getMethods()) != 1 {
		t.Fatalf("повтор выполнен при отключённом flood retry.")
	}
}

// TestAPINetworkRetry Повторы сетевых ошибок с заданной задержкой.
func TestAPINetworkRetry(t *testing.T) {
	var (
		m      *mockServer
		api    *API
		err    error
		client *flakyClient
		cid    = types.ChatID{ID: 100}
	)

	m = newMockServer(`{"ok":true,"result":{"message_id":1,"date":1700000000,"chat":{"id":100,"type":"private"}}}`)
	defer m.close()
	client = &flakyClient{err: errors.New("connection reset"), ok: m.srv.Client()}
	api = newMockClient(t, m, WithHTTPClient(client), WithRetry(3, time.Millisecond))
	if _, err = api.SendMessage(SendMessageRequest{ChatID: &cid, Text: "x"}); err != nil {
		t.Fatalf("SendMessage() после повторов вернул ошибку: %v.", err)
	}
	if client.calls != 2 {
		t.Fatalf("ожидалось два вызова HTTP, получено %d.", client.calls)
	}
}

// TestAPIBoolResult Разбор осмысленного булева результата метода
// checkBusinessAccountUsername: значение результата доступно вызывающему
// для обоих состояний.
func TestAPIBoolResult(t *testing.T) {
	const (
		answerTrue  = `{"ok":true,"result":true}`
		answerFalse = `{"ok":true,"result":false}`
	)

	var (
		m   *mockServer
		api *API
		err error
		ret bool
	)

	m = newMockServer(answerTrue, answerFalse)
	defer m.close()
	api = newMockClient(t, m)
	if ret, err = api.CheckBusinessAccountUsername(CheckBusinessAccountUsernameRequest{
		BusinessConnectionID: "conn",
		Username:             "free_name",
	}); err != nil || !ret {
		t.Fatalf("ожидался результат true без ошибки, получено: %v, %v.", ret, err)
	}
	if ret, err = api.CheckBusinessAccountUsername(CheckBusinessAccountUsernameRequest{
		BusinessConnectionID: "conn",
		Username:             "taken_name",
	}); err != nil || ret {
		t.Fatalf("ожидался результат false без ошибки, получено: %v, %v.", ret, err)
	}
}

// TestAPIWithContext Отмена вызова через контекст связанного handle.
func TestAPIWithContext(t *testing.T) {
	var (
		m      *mockServer
		api    *API
		err    error
		ctx    context.Context
		cancel context.CancelFunc
		cid    = types.ChatID{ID: 100}
	)

	m = newMockServer(`{"ok":true,"result":{"message_id":1,"date":1700000000,"chat":{"id":100,"type":"private"}}}`)
	defer m.close()
	api = newMockClient(t, m)
	ctx, cancel = context.WithCancel(t.Context())
	cancel()
	if _, err = api.WithContext(ctx).SendMessage(SendMessageRequest{ChatID: &cid, Text: "x"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("ожидалась ошибка context.Canceled, получено: %v.", err)
	}
}

// flakyClient HTTP-клиент, возвращающий ошибку заданное число раз.
type flakyClient struct {
	err   error
	ok    *http.Client
	calls int
}

// Do Первый вызов возвращает ошибку, последующие делегируются реальному клиенту.
func (c *flakyClient) Do(req *http.Request) (*http.Response, error) {
	c.calls++
	if c.calls == 1 {
		return nil, c.err
	}

	return c.ok.Do(req)
}

// TestGeneratedMethods Выборочная проверка сгенерированных методов: вызов,
// параметры и результат.
func TestGeneratedMethods(t *testing.T) {
	const (
		answerCount = `{"ok":true,"result":42}`
		tplWrong    = "параметр %q: ожидалось %q, получено %q."
	)

	var (
		m   *mockServer
		api *API
		err error
		cnt int64
		cid = types.ChatID{ID: 100}
	)

	m = newMockServer(answerCount)
	defer m.close()
	api = newMockClient(t, m)
	// answerCallbackQuery: bool-метод без результата.
	if err = api.AnswerCallbackQuery(AnswerCallbackQueryRequest{CallbackQueryID: "q-1"}); err != nil {
		t.Fatalf("AnswerCallbackQuery() вернул ошибку: %v.", err)
	}
	if got := m.getRequests()[0].Get("callback_query_id"); got != "q-1" {
		t.Errorf(tplWrong, "callback_query_id", "q-1", got)
	}
	if got := m.getMethods()[0]; got != "answerCallbackQuery" {
		t.Errorf(tplWrong, "метод", "answerCallbackQuery", got)
	}
	// getChatMemberCount: результат int64.
	if cnt, err = api.GetChatMemberCount(GetChatMemberCountRequest{ChatID: cid}); err != nil {
		t.Fatalf("GetChatMemberCount() вернул ошибку: %v.", err)
	}
	if cnt != 42 {
		t.Errorf("результат: ожидалось 42, получено %d.", cnt)
	}
	if got := m.getRequests()[1].Get("chat_id"); got != "100" {
		t.Errorf(tplWrong, "chat_id", "100", got)
	}
}
