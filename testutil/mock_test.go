package testutil

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

// Сбойный поток тела запроса.
type failBody struct {
	err error
}

// Read Реализация io.Reader, возвращающая ошибку.
func (b failBody) Read(p []byte) (int, error) {
	return 0, b.err
}

// Close Реализация io.Closer.
func (b failBody) Close() error {
	return nil
}

// TestMockHTTPClient Проверяет очередь ответов, ошибки и журнал запросов мока.
func TestMockHTTPClient(t *testing.T) {
	const (
		errNet      = "сетевой сбой"
		errRead     = "сбой чтения тела"
		tplFatalDo  = "Do() вернул неожиданную ошибку: %v."
		tplWantErr  = "Do() не вернул ожидаемую ошибку."
		tplWrongLen = "Журнал запросов: ожидалось %d, получено %d."
		tplWrongBd  = "Журнал тел: ожидалось %q, получено %q."
	)

	var (
		m    *MockHTTPClient
		req  *http.Request
		resp *http.Response
		err  error
	)

	m = NewMockHTTPClient()
	m.QueueJSON(`{"id":1}`).QueueError(400, "bad request").QueueNetworkError(errors.New(errNet))
	// Успешный ответ.
	if req, err = http.NewRequestWithContext(t.Context(), http.MethodPost, "https://api.telegram.org/botT/getMe", io.NopCloser(io.LimitReader(nil, 0))); err != nil {
		t.Fatalf("NewRequestWithContext() вернул ошибку: %v.", err)
	}
	if resp, err = m.Do(req); err != nil {
		t.Fatalf(tplFatalDo, err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("HTTP-статус: ожидался 200, получен %d.", resp.StatusCode)
	}
	_ = resp.Body.Close()
	// Ответ с ошибкой Bot API: мок возвращает HTTP-ответ с телом конверта ошибки без Go-ошибки.
	if resp, err = m.Do(req); err != nil {
		t.Fatalf(tplFatalDo, err)
	}
	if body, _ := io.ReadAll(resp.Body); !strings.Contains(string(body), `"ok":false`) {
		t.Errorf("Тело ответа QueueError: %s.", body)
	}
	_ = resp.Body.Close()
	// Сетевая ошибка.
	if _, err = m.Do(req); err == nil || err.Error() != errNet {
		t.Error(tplWantErr)
	}
	// Исчерпанная очередь.
	if _, err = m.Do(req); err == nil {
		t.Error(tplWantErr)
	}
	if len(m.Requests()) != 4 {
		t.Errorf(tplWrongLen, 4, len(m.Requests()))
	}
	if len(m.Bodies()) != 4 || m.Bodies()[0] != "" {
		t.Errorf(tplWrongBd, "", m.Bodies())
	}
	// Ошибка чтения тела запроса.
	if req, err = http.NewRequestWithContext(t.Context(), http.MethodPost, "https://api.telegram.org/", failBody{err: errors.New(errRead)}); err != nil {
		t.Fatalf("NewRequestWithContext() вернул ошибку: %v.", err)
	}
	if _, err = m.Do(req); err == nil {
		t.Error(tplWantErr)
	}
}
