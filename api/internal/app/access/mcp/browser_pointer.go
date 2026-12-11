package mcp

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

const (
	browserPointerDataPrefix = "⌖data "
	browserPointerVersion    = 1
	browserPointerMaxInput   = 64 << 10
	browserPointerMaxItems   = 10
	browserPointerScanChunk  = 4096
	browserPointerTitleRunes = 60
	browserPointerQuoteRunes = 200
)

var errBrowserNoPointer = errors.New("mcp: browser_resolve: no '⌖data {...}' line found in the pointer text; pass the pasted pointer in full")

type browserPointer struct {
	V     int               `json:"v"`
	Tab   string            `json:"tab"`
	URL   string            `json:"url"`
	Title string            `json:"title"`
	Kind  string            `json:"kind"`
	Items []json.RawMessage `json:"items"`
	More  int               `json:"more"`
	Quote string            `json:"quote"`
}

func (p browserPointer) summary() (
	text string,
) {
	text = fmt.Sprintf("%s · %s · tab %s", p.Kind, p.URL, p.Tab)
	if p.Title != "" {
		text += fmt.Sprintf(" · %q", browserTruncate(p.Title, browserPointerTitleRunes))
	}
	if p.Quote != "" {
		text += fmt.Sprintf("\nquote: %q", browserTruncate(p.Quote, browserPointerQuoteRunes))
	}
	return text
}

func (p browserPointer) itemLabels() (
	labels string,
) {
	parts := make([]string, 0, len(p.Items))
	for _, raw := range p.Items {
		parts = append(parts, decodeBrowserPointerItem(raw).label())
	}
	return strings.Join(parts, "; ")
}

func parseBrowserPointers(
	text string,
) (
	pointers []browserPointer,
	err error,
) {
	if len(text) > browserPointerMaxInput {
		return nil, fmt.Errorf("mcp: browser_resolve: pointer text is %d bytes; the limit is %d", len(text), browserPointerMaxInput)
	}
	scanner := bufio.NewScanner(strings.NewReader(text))
	scanner.Buffer(make([]byte, 0, browserPointerScanChunk), browserPointerMaxInput+1)
	for scanner.Scan() {
		payload, ok := strings.CutPrefix(strings.TrimSpace(scanner.Text()), browserPointerDataPrefix)
		if !ok {
			continue
		}
		pointer, err := parseBrowserPointer(payload, len(pointers)+1)
		if err != nil {
			return nil, err
		}
		pointers = append(pointers, pointer)
	}
	if err = scanner.Err(); err != nil {
		return nil, fmt.Errorf("mcp: browser_resolve: read pointer text: %w", err)
	}
	if len(pointers) == 0 {
		return nil, errBrowserNoPointer
	}
	return pointers, nil
}

func parseBrowserPointer(
	payload string,
	number int,
) (
	pointer browserPointer,
	err error,
) {
	if err = json.Unmarshal([]byte(payload), &pointer); err != nil {
		return browserPointer{}, fmt.Errorf("mcp: browser_resolve: pointer %d: ⌖data is not valid JSON: %w", number, err)
	}
	switch {
	case pointer.V != browserPointerVersion:
		return browserPointer{}, fmt.Errorf("mcp: browser_resolve: pointer %d: unsupported pointer version %d (expected %d)", number, pointer.V, browserPointerVersion)
	case pointer.Tab == "":
		return browserPointer{}, fmt.Errorf("mcp: browser_resolve: pointer %d: no tab id", number)
	case len(pointer.Items) == 0:
		return browserPointer{}, fmt.Errorf("mcp: browser_resolve: pointer %d: no items", number)
	case len(pointer.Items) > browserPointerMaxItems:
		return browserPointer{}, fmt.Errorf("mcp: browser_resolve: pointer %d: %d items; the limit is %d", number, len(pointer.Items), browserPointerMaxItems)
	}
	return pointer, nil
}

func browserTruncate(
	text string,
	limit int,
) (
	truncated string,
) {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit]) + "…"
}
