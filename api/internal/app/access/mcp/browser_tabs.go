package mcp

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

var (
	errBrowserNoTab    = errors.New("this chat has no browser tab; call browser_open first")
	errBrowserTabField = errors.New("tab must be a string")
)

func (b *BrowserTools) pickTab(
	threadID string,
	fields map[string]json.RawMessage,
) (
	tabID string,
	err error,
) {
	var named string
	if raw, ok := fields[browserTabField]; ok {
		if err = json.Unmarshal(raw, &named); err != nil {
			return "", errBrowserTabField
		}
	}
	if named != "" {
		return named, nil
	}
	ids := browserTabIDs(b.access.Tabs(threadID))
	switch len(ids) {
	case 0:
		return "", errBrowserNoTab
	case 1:
		return ids[0], nil
	}
	return "", fmt.Errorf("this chat has several tabs (%s); pass tab", strings.Join(ids, ", "))
}

func browserTabIDs(
	raw json.RawMessage,
) (
	ids []string,
) {
	var tabs []struct {
		ID string `json:"id"`
	}
	if json.Unmarshal(raw, &tabs) != nil {
		return nil
	}
	ids = make([]string, 0, len(tabs))
	for _, tab := range tabs {
		ids = append(ids, tab.ID)
	}
	return ids
}

func browserTabURL(
	raw json.RawMessage,
	id string,
) (
	url string,
	found bool,
) {
	var tabs []struct {
		ID  string `json:"id"`
		URL string `json:"url"`
	}
	if json.Unmarshal(raw, &tabs) != nil {
		return "", false
	}
	for _, tab := range tabs {
		if tab.ID == id {
			return tab.URL, true
		}
	}
	return "", false
}
