package infrastructure

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"
)

// lokiEntry — одна запись лога для буфера
type lokiEntry struct {
	ts      time.Time
	payload []byte
}

// LokiWriter — асинхронный WriteSyncer, пишущий в Loki через HTTP API.
// Буферизует записи и отправляет батчами; при недоступности Loki
// записи не теряются — они ждут в канале до maxBuf сообщений.
type LokiWriter struct {
	url     string
	service string
	client  *http.Client

	mu   sync.Mutex
	buf  []lokiEntry    // накопленный батч
	ch   chan lokiEntry // канал между Write() и воркером
	done chan struct{}  // сигнал остановки
	wg   sync.WaitGroup
}

const (
	maxBuf       = 1024            // максимум записей в канале
	flushEvery   = 2 * time.Second // интервал принудительного флаша
	maxBatchSize = 100             // максимум записей в одном HTTP-запросе
	retryCount   = 3               // количество попыток отправки
	retryDelay   = 500 * time.Millisecond
)

func newLokiWriter(lokiURL, service string) *LokiWriter {
	w := &LokiWriter{
		url:     lokiURL,
		service: service,
		client:  &http.Client{Timeout: 5 * time.Second},
		ch:      make(chan lokiEntry, maxBuf),
		done:    make(chan struct{}),
	}
	w.wg.Add(1)
	go w.worker()
	return w
}

// Write реализует io.Writer — вызывается zap синхронно.
// Мы только кладём запись в канал и сразу возвращаем управление.
func (w *LokiWriter) Write(p []byte) (int, error) {
	entry := lokiEntry{
		ts:      time.Now(),
		payload: make([]byte, len(p)),
	}
	copy(entry.payload, p)

	select {
	case w.ch <- entry:
	default:
		// Канал переполнен — пропускаем, чтобы не блокировать приложение.
		// В реальных условиях это сигнал, что Loki недоступен долго.
		fmt.Fprintf(os.Stderr, "loki: buffer full, dropping log entry\n")
	}
	return len(p), nil
}

// Sync реализует zapcore.WriteSyncer — ждём отправки накопленного буфера.
func (w *LokiWriter) Sync() error {
	w.flush()
	return nil
}

// Close останавливает воркер и дожидается отправки оставшихся логов.
func (w *LokiWriter) Close() {
	close(w.done)
	w.wg.Wait()
}

// worker — фоновая горутина: собирает батч и флашит по таймеру или размеру.
func (w *LokiWriter) worker() {
	defer w.wg.Done()
	ticker := time.NewTicker(flushEvery)
	defer ticker.Stop()

	for {
		select {
		case entry := <-w.ch:
			w.mu.Lock()
			w.buf = append(w.buf, entry)
			full := len(w.buf) >= maxBatchSize
			w.mu.Unlock()
			if full {
				w.flush()
			}

		case <-ticker.C:
			w.flush()

		case <-w.done:
			// Дочитываем оставшееся из канала
			for {
				select {
				case entry := <-w.ch:
					w.mu.Lock()
					w.buf = append(w.buf, entry)
					w.mu.Unlock()
				default:
					w.flush()
					return
				}
			}
		}
	}
}

// flush отправляет накопленный буфер в Loki.
func (w *LokiWriter) flush() {
	w.mu.Lock()
	if len(w.buf) == 0 {
		w.mu.Unlock()
		return
	}
	batch := w.buf
	w.buf = nil
	w.mu.Unlock()

	w.sendWithRetry(batch)
}

// Loki Push API payload.
// values — массив пар [timestamp_ns_as_string, log_line].
// Важно: timestamp обязан быть строкой, иначе Loki вернёт HTTP 400.
type lokiPushPayload struct {
	Streams []lokiStream `json:"streams"`
}

type lokiStream struct {
	Stream map[string]string `json:"stream"`
	Values [][]string        `json:"values"` // [["ts_ns_string", "line"], ...]
}

func (w *LokiWriter) sendWithRetry(batch []lokiEntry) {
	values := make([][]string, 0, len(batch))
	for _, e := range batch {
		values = append(values, []string{
			fmt.Sprintf("%d", e.ts.UnixNano()), // строка — обязательно!
			string(bytes.TrimRight(e.payload, "\n")),
		})
	}

	payload := lokiPushPayload{
		Streams: []lokiStream{
			{
				Stream: map[string]string{"service": w.service},
				Values: values,
			},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		fmt.Fprintf(os.Stderr, "loki: marshal error: %v\n", err)
		return
	}

	for attempt := 1; attempt <= retryCount; attempt++ {
		err = w.send(body)
		if err == nil {
			return
		}
		fmt.Fprintf(os.Stderr, "loki: send attempt %d/%d failed: %v\n", attempt, retryCount, err)
		if attempt < retryCount {
			time.Sleep(retryDelay * time.Duration(attempt)) // экспоненциальный backoff
		}
	}
	fmt.Fprintf(os.Stderr, "loki: gave up after %d attempts, %d entries dropped\n", retryCount, len(batch))
}

func (w *LokiWriter) send(body []byte) error {
	resp, err := w.client.Post(
		w.url+"/loki/api/v1/push",
		"application/json",
		bytes.NewReader(body),
	)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return nil
}
