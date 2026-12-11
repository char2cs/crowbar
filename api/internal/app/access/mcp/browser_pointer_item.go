package mcp

import (
	"encoding/json"
	"fmt"
)

const browserItemNameRunes = 60

type browserPointerItem struct {
	Tag  string `json:"tag"`
	Role string `json:"role"`
	Name string `json:"name"`
	Text string `json:"text"`
}

func (it browserPointerItem) label() (
	text string,
) {
	name := it.Name
	if name == "" {
		name = it.Text
	}
	name = browserTruncate(name, browserItemNameRunes)
	if name == "" {
		return it.Tag
	}
	return fmt.Sprintf("%s %q", it.Tag, name)
}

func decodeBrowserPointerItem(
	raw json.RawMessage,
) (
	item browserPointerItem,
) {
	if json.Unmarshal(raw, &item) != nil {
		return browserPointerItem{}
	}
	return item
}
