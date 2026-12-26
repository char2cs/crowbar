package pointer

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

const (
	dataPrefix = "⌖data "
	version    = 1
	maxInput   = 64 << 10
	maxItems   = 10
	scanChunk  = 4096
	titleRunes = 60
	quoteRunes = 200
)

var errNoPointer = errors.New("mcp: browser_resolve: no '⌖data {...}' line found in the pointer text; pass the pasted pointer in full")

type Pointer struct {
	V     int               `json:"v"`
	Tab   string            `json:"tab"`
	URL   string            `json:"url"`
	Title string            `json:"title"`
	Kind  string            `json:"kind"`
	Items []json.RawMessage `json:"items"`
	More  int               `json:"more"`
	Quote string            `json:"quote"`
}

func (p Pointer) Summary() (
	text string,
) {
	text = fmt.Sprintf("%s · %s · tab %s", p.Kind, p.URL, p.Tab)
	if p.Title != "" {
		text += fmt.Sprintf(" · %q", truncate(p.Title, titleRunes))
	}
	if p.Quote != "" {
		text += fmt.Sprintf("\nquote: %q", truncate(p.Quote, quoteRunes))
	}
	return text
}

func (p Pointer) ItemLabels() (
	labels string,
) {
	parts := make([]string, 0, len(p.Items))
	for _, raw := range p.Items {
		parts = append(parts, DecodeItem(raw).Label())
	}
	return strings.Join(parts, "; ")
}

func Parse(
	text string,
) (
	pointers []Pointer,
	err error,
) {
	if len(text) > maxInput {
		return nil, fmt.Errorf("mcp: browser_resolve: pointer text is %d bytes; the limit is %d", len(text), maxInput)
	}
	scanner := bufio.NewScanner(strings.NewReader(text))
	scanner.Buffer(make([]byte, 0, scanChunk), maxInput+1)
	for scanner.Scan() {
		payload, ok := strings.CutPrefix(strings.TrimSpace(scanner.Text()), dataPrefix)
		if !ok {
			continue
		}
		pointer, err := parseOne(payload, len(pointers)+1)
		if err != nil {
			return nil, err
		}
		pointers = append(pointers, pointer)
	}
	if err = scanner.Err(); err != nil {
		return nil, fmt.Errorf("mcp: browser_resolve: read pointer text: %w", err)
	}
	if len(pointers) == 0 {
		return nil, errNoPointer
	}
	return pointers, nil
}

func parseOne(
	payload string,
	number int,
) (
	pointer Pointer,
	err error,
) {
	if err = json.Unmarshal([]byte(payload), &pointer); err != nil {
		return Pointer{}, fmt.Errorf("mcp: browser_resolve: pointer %d: ⌖data is not valid JSON: %w", number, err)
	}
	switch {
	case pointer.V != version:
		return Pointer{}, fmt.Errorf("mcp: browser_resolve: pointer %d: unsupported pointer version %d (expected %d)", number, pointer.V, version)
	case pointer.Tab == "":
		return Pointer{}, fmt.Errorf("mcp: browser_resolve: pointer %d: no tab id", number)
	case len(pointer.Items) == 0:
		return Pointer{}, fmt.Errorf("mcp: browser_resolve: pointer %d: no items", number)
	case len(pointer.Items) > maxItems:
		return Pointer{}, fmt.Errorf("mcp: browser_resolve: pointer %d: %d items; the limit is %d", number, len(pointer.Items), maxItems)
	}
	return pointer, nil
}

func truncate(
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
