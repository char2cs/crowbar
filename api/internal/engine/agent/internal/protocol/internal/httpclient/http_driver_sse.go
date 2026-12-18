package httpclient

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/httpwire"
)

const sseInitialBuffer = 64 << 10

func readEvents(
	r io.Reader,
	emit func(httpwire.HttpDriverSSEEvent) bool,
) error {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, sseInitialBuffer), maxResponse)
	var ev httpwire.HttpDriverSSEEvent
	var data []string
	apply := func(line string) {
		field, value, _ := strings.Cut(line, ":")
		value = strings.TrimPrefix(value, " ")
		switch {
		case line[0] == ':':
		case field == "event":
			ev.Name = value
		case field == "data":
			data = append(data, value)
		case field == "id" && !strings.ContainsRune(value, 0):
			ev.Id = value
		}
	}
	dispatch := func() bool {
		defer func() { ev.Name, data = "", nil }()
		if len(data) == 0 {
			return true
		}
		ev.Data = strings.Join(data, "\n")
		if ev.Name == "" {
			ev.Name = "message"
		}
		return emit(ev)
	}
	for sc.Scan() {
		line := sc.Text()
		if line != "" {
			apply(line)
			continue
		}
		if !dispatch() {
			return nil
		}
	}
	return sc.Err()
}

func (c *HTTPDriverClient) openStream(parent context.Context) {
	c.mu.Lock()
	defer c.mu.Unlock()
	alreadyOpen := c.started || c.isClosed()
	if alreadyOpen || !c.streamResolvable() {
		return
	}
	target, err := c.expandPath(c.cfg.StreamPath, c.captured)
	if err != nil {
		return
	}
	c.started = true
	c.wg.Add(1)
	go c.stream(parent, target)
}

func (c *HTTPDriverClient) streamResolvable() bool {
	return c.cfg.StreamPath != "" && missing(c.cfg.StreamPath, c.captured) == ""
}

func (c *HTTPDriverClient) stream(
	parent context.Context,
	target string,
) {
	defer c.wg.Done()
	defer c.end.Do(func() { close(c.frames) })
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	defer c.abortOnClose(cancel)()
	var lastID string
	for failures := 0; ; {
		got, err := c.connect(ctx, target, &lastID)
		if ctx.Err() != nil {
			return
		}
		if got {
			failures = 0
		}
		failures++
		if failures > c.cfg.MaxReconnects {
			c.push(ctx, httpwire.HTTPDriverFrame{Err: fmt.Errorf("httpdriver: stream: gave up after %d reconnects: %w", failures-1, err)})
			return
		}
		wait, stop := context.WithTimeout(ctx, c.cfg.Backoff(failures))
		<-wait.Done()
		stop()
	}
}

func (c *HTTPDriverClient) connect(
	ctx context.Context,
	target string,
	lastID *string,
) (
	got bool,
	err error,
) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return false, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Accept", "text/event-stream")
	if *lastID != "" {
		req.Header.Set("Last-Event-ID", *lastID)
	}
	c.authorize(req)
	resp, err := c.http.Do(req)
	if err != nil {
		return false, fmt.Errorf("connect: %w", err)
	}
	defer closeBody(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("status %d", resp.StatusCode)
	}
	err = readEvents(resp.Body, func(ev httpwire.HttpDriverSSEEvent) bool {
		if ev.Id != "" {
			*lastID = ev.Id
		}
		return c.push(ctx, toFrame(ev))
	})
	return true, err
}

func toFrame(ev httpwire.HttpDriverSSEEvent) httpwire.HTTPDriverFrame {
	if !json.Valid([]byte(ev.Data)) {
		return httpwire.HTTPDriverFrame{Method: ev.Name, Err: fmt.Errorf("httpdriver: stream: event %q has non-JSON data", ev.Name)}
	}
	return httpwire.HTTPDriverFrame{Method: ev.Name, Params: json.RawMessage(ev.Data)}
}

func (c *HTTPDriverClient) push(
	ctx context.Context,
	f httpwire.HTTPDriverFrame,
) bool {
	select {
	case c.frames <- f:
		return true
	case <-ctx.Done():
		return false
	}
}
