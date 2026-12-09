package protocol

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const sseBuffer = 64 << 10

func readEvents(
	r io.Reader,
	emit func(httpDriverSSEEvent) bool,
) error {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, sseBuffer), maxResponse)
	var ev httpDriverSSEEvent
	var data []string
	dispatch := func() bool {
		defer func() { ev.name, data = "", nil }()
		if len(data) == 0 {
			return true
		}
		ev.data = strings.Join(data, "\n")
		if ev.name == "" {
			ev.name = "message"
		}
		return emit(ev)
	}
	consume := func(line string) bool {
		if line == "" {
			return dispatch()
		}
		field, value, _ := strings.Cut(line, ":")
		value = strings.TrimPrefix(value, " ")
		switch {
		case line[0] == ':':
		case field == "event":
			ev.name = value
		case field == "data":
			data = append(data, value)
		case field == "id" && !strings.ContainsRune(value, 0):
			ev.id = value
		}
		return true
	}
	for sc.Scan() {
		if !consume(sc.Text()) {
			return nil
		}
	}
	return sc.Err()
}

func (c *HTTPDriverClient) openStream(ctx context.Context) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.started || c.closed {
		return
	}
	if c.cfg.StreamPath == "" || missing(c.cfg.StreamPath, c.captured) != "" {
		return
	}
	target, err := c.expandPath(c.cfg.StreamPath, c.captured)
	if err != nil {
		return
	}
	c.started = true
	c.wg.Add(1)
	go c.stream(context.WithoutCancel(ctx), target)
}

func (c *HTTPDriverClient) stream(
	parent context.Context,
	target string,
) {
	defer c.wg.Done()
	defer c.end.Do(func() { close(c.frames) })
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	defer c.cancelOnClose(cancel)()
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
			c.push(ctx, HTTPDriverFrame{Err: fmt.Errorf("httpdriver: stream: gave up after %d reconnects: %w", failures-1, err)})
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
	err = readEvents(resp.Body, func(ev httpDriverSSEEvent) bool {
		if ev.id != "" {
			*lastID = ev.id
		}
		return c.push(ctx, toFrame(ev))
	})
	return true, err
}

func toFrame(ev httpDriverSSEEvent) HTTPDriverFrame {
	if !json.Valid([]byte(ev.data)) {
		return HTTPDriverFrame{Method: ev.name, Err: fmt.Errorf("httpdriver: stream: event %q has non-JSON data", ev.name)}
	}
	return HTTPDriverFrame{Method: ev.name, Params: json.RawMessage(ev.data)}
}

func (c *HTTPDriverClient) push(
	ctx context.Context,
	f HTTPDriverFrame,
) bool {
	select {
	case c.frames <- f:
		return true
	case <-ctx.Done():
		return false
	}
}
