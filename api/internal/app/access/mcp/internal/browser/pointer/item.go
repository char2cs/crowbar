package pointer

import (
	"encoding/json"
	"fmt"
)

const itemNameRunes = 60

type Item struct {
	Tag  string `json:"tag"`
	Role string `json:"role"`
	Name string `json:"name"`
	Text string `json:"text"`
}

func (it Item) Label() (
	text string,
) {
	name := it.Name
	if name == "" {
		name = it.Text
	}
	name = truncate(name, itemNameRunes)
	if name == "" {
		return it.Tag
	}
	return fmt.Sprintf("%s %q", it.Tag, name)
}

func DecodeItem(
	raw json.RawMessage,
) (
	item Item,
) {
	if json.Unmarshal(raw, &item) != nil {
		return Item{}
	}
	return item
}
