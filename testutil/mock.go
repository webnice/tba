// Package testutil — помощники тестирования приложений.
package testutil

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

// MockHTTPClient Мок HTTP-клиента для тестов ботов: отвечает на вызовы
// заранее заданными ответами и фиксирует принятые запросы.
type MockHTTPClient struct {
	// mux Защита очереди и журнала.
	mux sync.Mutex
	// responses Очередь ответов; последний ответ повторяется, пока очередь не пуста до конца.
	responses []mockResponse
	// requests Журнал принятых запросов.
	requests []*http.Request
	// bodies Журнал тел принятых запросов.
	bodies []string
}

// mockResponse Ответ мока: тело и ошибка вызова.
type mockResponse struct {
	// body Тело ответа.
	body string
	// err Ошибка вызова; nil — ответ возвращается успешно.
	err error
	// status HTTP-код ответа.
	status int
}

// NewMockHTTPClient Создаёт мок HTTP-клиента с пустой очередью ответов.
func NewMockHTTPClient() (ret *MockHTTPClient) {
	ret = &MockHTTPClient{responses: []mockResponse{}}

	return
}

// Do Реализация интерфейса HTTPClient: выборка следующего ответа очереди
// и фиксация запроса в журнале.
func (m *MockHTTPClient) Do(req *http.Request) (ret *http.Response, err error) {
	const tplReadBody = "Чтение тела запроса моком: %v."

	var (
		resp mockResponse
		ok   bool
		body []byte
	)

	if body, err = io.ReadAll(req.Body); err != nil {
		err = fmt.Errorf(tplReadBody, err)

		return
	}
	m.mux.Lock()
	m.requests = append(m.requests, req)
	m.bodies = append(m.bodies, string(body))
	if len(m.responses) > 0 {
		resp = m.responses[0]
		m.responses = m.responses[1:]
		ok = true
	}
	m.mux.Unlock()
	if !ok {
		err = fmt.Errorf("Очередь ответов мока исчерпана.")

		return
	}
	if resp.err != nil {
		err = resp.err

		return
	}
	ret = &http.Response{
		StatusCode: resp.statusOrDefault(),
		Body:       io.NopCloser(strings.NewReader(resp.body)),
		Header:     make(http.Header),
	}

	return
}

// statusOrDefault HTTP-код ответа; по умолчанию 200.
func (r mockResponse) statusOrDefault() (ret int) {
	if ret = r.status; ret == 0 {
		ret = http.StatusOK
	}

	return
}

// QueueJSON Добавляет в очередь успешный ответ Bot API с результатом result
// в формате JSON, например QueueJSON(`{"id":1}`).
func (m *MockHTTPClient) QueueJSON(result string) (ret *MockHTTPClient) {
	const tplResponseJSON = `{"ok":true,"result":%s}`

	m.mux.Lock()
	m.responses = append(m.responses, mockResponse{body: fmt.Sprintf(tplResponseJSON, result)})
	m.mux.Unlock()
	ret = m

	return
}

// QueueError Добавляет в очередь ответ-ошибку Bot API с кодом и описанием.
func (m *MockHTTPClient) QueueError(code int, description string) (ret *MockHTTPClient) {
	const tplResponseError = `{"ok":false,"error_code":%d,"description":%s}`

	m.mux.Lock()
	m.responses = append(m.responses, mockResponse{
		body: fmt.Sprintf(tplResponseError, code, strconv.Quote(description)),
	})
	m.mux.Unlock()
	ret = m

	return
}

// QueueNetworkError Добавляет в очередь сетевую ошибку вызова.
func (m *MockHTTPClient) QueueNetworkError(err error) (ret *MockHTTPClient) {
	m.mux.Lock()
	m.responses = append(m.responses, mockResponse{err: err})
	m.mux.Unlock()
	ret = m

	return
}

// Requests Возвращает копию журнала принятых запросов.
func (m *MockHTTPClient) Requests() (ret []*http.Request) {
	m.mux.Lock()
	ret = append(ret, m.requests...)
	m.mux.Unlock()

	return
}

// Bodies Возвращает копию журнала тел принятых запросов.
func (m *MockHTTPClient) Bodies() (ret []string) {
	m.mux.Lock()
	ret = append(ret, m.bodies...)
	m.mux.Unlock()

	return
}
