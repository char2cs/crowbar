package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/httpwire"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

func missing(
	tmpl string,
	values map[string]string,
) string {
	for rest := tmpl; ; {
		open := strings.IndexByte(rest, '{')
		if open < 0 {
			return ""
		}
		name, after, closed := strings.Cut(rest[open+1:], "}")
		if !closed {
			return ""
		}
		if !isPlaceholderName(name) {
			rest = rest[open+1:]
			continue
		}
		if _, ok := values[name]; !ok {
			return name
		}
		rest = after
	}
}

func isPlaceholderName(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		if !isPlaceholderRune(r) {
			return false
		}
	}
	return true
}

func isPlaceholderRune(r rune) bool {
	return r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9'
}

func (c *httpClient) expandPath(
	tmpl string,
	values map[string]string,
) (
	string,
	error,
) {
	if name := missing(tmpl, values); name != "" {
		return "", fmt.Errorf("no value for {%s}", name)
	}
	escaped := make(map[string]string, len(values))
	for k, v := range values {
		escaped[k] = url.PathEscape(v)
	}
	return strings.TrimRight(c.cfg.BaseURL, "/") + mapping.Substitute(tmpl, escaped), nil
}

func paramValues(raw json.RawMessage) (
	values map[string]string,
	err error,
) {
	values = map[string]string{}
	if len(bytes.TrimSpace(raw)) == 0 {
		return values, nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var obj map[string]any
	if err := dec.Decode(&obj); err != nil {
		return nil, fmt.Errorf("params: %w", err)
	}
	for k, v := range obj {
		switch s := v.(type) {
		case string:
			values[k] = s
		case json.Number:
			values[k] = s.String()
		case bool:
			values[k] = fmt.Sprint(s)
		}
	}
	return values, nil
}

const (
	errPrefix       = "httpdriver"
	headerContent   = "Content-Type"
	contentTypeJSON = "application/json"
)

func (c *httpClient) do(
	ctx context.Context,
	name string,
	params map[string]string,
) (
	json.RawMessage,
	error,
) {
	req, ok := c.cfg.Requests[name]
	if !ok {
		return nil, fmt.Errorf("%s: unknown request %q", errPrefix, name)
	}
	hreq, cancel, err := c.build(ctx, name, req, params)
	if err != nil {
		return nil, err
	}
	defer cancel()
	raw, err := c.send(name, req, hreq)
	if err != nil {
		return nil, err
	}
	if err := c.capture(name, req, raw); err != nil {
		return nil, err
	}
	return raw, nil
}

func (c *httpClient) build(
	ctx context.Context,
	name string,
	req httpwire.Request,
	params map[string]string,
) (
	*http.Request,
	context.CancelFunc,
	error,
) {
	values := c.snapshot(params)
	target, err := c.expandPath(req.Path, values)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %s: %w", errPrefix, name, err)
	}
	body, err := requestBody(req, values)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %s: %w", errPrefix, name, err)
	}
	ctx, cancel := context.WithTimeout(ctx, c.cfg.Timeout)
	release := c.abortOnClose(cancel)
	hreq, err := http.NewRequestWithContext(ctx, cmpMethod(req.Method), target, body)
	if err != nil {
		release()
		cancel()
		return nil, nil, fmt.Errorf("%s: %s: build request: %w", errPrefix, name, err)
	}
	if body != nil {
		hreq.Header.Set(headerContent, contentTypeJSON)
	}
	c.authorize(hreq)
	return hreq, func() { release(); cancel() }, nil
}

func (c *httpClient) send(
	name string,
	req httpwire.Request,
	hreq *http.Request,
) (
	[]byte,
	error,
) {
	resp, err := c.http.Do(hreq)
	if err != nil {
		return nil, fmt.Errorf("%s: %s: %w", errPrefix, name, err)
	}
	defer closeBody(resp.Body)
	if !statusOK(req, resp.StatusCode) {
		return nil, fmt.Errorf("%s: %s: status %d", errPrefix, name, resp.StatusCode)
	}
	return readBody(name, resp.Body)
}

func readBody(
	name string,
	body io.Reader,
) (
	[]byte,
	error,
) {
	raw, err := io.ReadAll(io.LimitReader(body, maxResponse))
	if err != nil {
		return nil, fmt.Errorf("%s: %s: read response: %w", errPrefix, name, err)
	}
	return raw, nil
}

func requestBody(
	req httpwire.Request,
	values map[string]string,
) (
	io.Reader,
	error,
) {
	if req.Body == nil {
		return nil, nil
	}
	raw, err := json.Marshal(mapping.ExpandTree(req.Body, values, nil))
	if err != nil {
		return nil, fmt.Errorf("encode body: %w", err)
	}
	return bytes.NewReader(raw), nil
}

func (c *httpClient) abortOnClose(cancel context.CancelFunc) (release func()) {
	released := make(chan struct{})
	go func() {
		select {
		case <-c.done:
			cancel()
		case <-released:
		}
	}()
	return func() { close(released) }
}

func (c *httpClient) capture(
	name string,
	req httpwire.Request,
	raw []byte,
) error {
	if len(req.Capture) == 0 {
		return nil
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return fmt.Errorf("%s: %s: parse response: %w", errPrefix, name, err)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for field, path := range req.Capture {
		if v, ok := mapping.Scalar(decoded, descriptor.Paths(path)); ok {
			c.captured[field] = v
		}
	}
	return nil
}

func cmpMethod(m string) string {
	if m == "" {
		return http.MethodPost
	}
	return m
}

func statusOK(
	req httpwire.Request,
	status int,
) bool {
	if len(req.OKStatus) == 0 {
		return status >= 200 && status < 300
	}
	return slices.Contains(req.OKStatus, status)
}

func closeBody(b io.Closer) {
	if err := b.Close(); err != nil {
		slog.Debug(errPrefix+": close body", "err", err)
	}
}
