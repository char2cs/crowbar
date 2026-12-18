package httpclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/httpwire"
)

const (
	defaultTimeout = 30 * time.Second
	defaultRetries = 5
	maxResponse    = 8 << 20
	frameBuffer    = 64
	backoffStep    = 500 * time.Millisecond
)

type HTTPDriverClient struct {
	cfg    httpwire.HTTPDriverConfig
	http   *http.Client
	frames chan httpwire.HTTPDriverFrame
	done   chan struct{}
	halt   sync.Once
	wg     sync.WaitGroup
	end    sync.Once

	mu       sync.Mutex
	captured map[string]string
	started  bool
}

func NewHTTPDriverClient(cfg httpwire.HTTPDriverConfig) *HTTPDriverClient {
	if cfg.Timeout <= 0 {
		cfg.Timeout = defaultTimeout
	}
	if cfg.MaxReconnects <= 0 {
		cfg.MaxReconnects = defaultRetries
	}
	if cfg.Backoff == nil {
		cfg.Backoff = func(attempt int) time.Duration { return time.Duration(attempt) * backoffStep }
	}
	if cfg.HTTP == nil {
		cfg.HTTP = &http.Client{}
	}
	return &HTTPDriverClient{
		cfg: cfg, http: cfg.HTTP,
		frames: make(chan httpwire.HTTPDriverFrame, frameBuffer), done: make(chan struct{}),
		captured: map[string]string{},
	}
}

func (c *HTTPDriverClient) Call(
	ctx context.Context,
	name string,
	params json.RawMessage,
) (
	json.RawMessage,
	error,
) {
	values, err := paramValues(params)
	if err != nil {
		return nil, fmt.Errorf("httpdriver: %s: %w", name, err)
	}
	return c.call(ctx, name, values)
}

func (c *HTTPDriverClient) Reply(
	ctx context.Context,
	requestName string,
	askID string,
	payload json.RawMessage,
) error {
	values, err := paramValues(payload)
	if err != nil {
		return fmt.Errorf("httpdriver: %s: %w", requestName, err)
	}
	values["ask_id"] = askID
	_, err = c.call(ctx, requestName, values)
	return err
}

func (c *HTTPDriverClient) call(
	ctx context.Context,
	name string,
	values map[string]string,
) (
	json.RawMessage,
	error,
) {
	if c.isClosed() {
		return nil, errors.New("httpdriver: closed")
	}
	out, err := c.do(ctx, name, values)
	if err != nil {
		return nil, err
	}
	c.openStream(context.WithoutCancel(ctx))
	return out, nil
}

func (c *HTTPDriverClient) Frames() <-chan httpwire.HTTPDriverFrame { return c.frames }

func (c *HTTPDriverClient) Close() error {
	c.mu.Lock()
	c.halt.Do(func() { close(c.done) })
	c.mu.Unlock()
	c.wg.Wait()
	c.end.Do(func() { close(c.frames) })
	return nil
}

func (c *HTTPDriverClient) isClosed() bool {
	select {
	case <-c.done:
		return true
	default:
		return false
	}
}

func (c *HTTPDriverClient) snapshot(params map[string]string) (out map[string]string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	out = make(map[string]string, len(c.captured)+len(params))
	for k, v := range c.captured {
		out[k] = v
	}
	for k, v := range params {
		out[k] = v
	}
	return out
}

func (c *HTTPDriverClient) authorize(r *http.Request) {
	if c.cfg.Bearer != "" {
		r.Header.Set("Authorization", "Bearer "+c.cfg.Bearer)
	}
}
