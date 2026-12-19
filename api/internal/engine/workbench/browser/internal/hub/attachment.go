package hub

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/browser/internal/contract"
)

type attachment struct {
	hub  *hub
	peer contract.Peer
	tabs map[string]tab
}

func (a *attachment) Receive(raw []byte) {
	decoded, ok := decodeFrame(raw)
	if !ok {
		return
	}
	switch decoded.Type {
	case frameTabs:
		a.replaceTabs(decoded.Tabs)
	case frameResponse:
		a.hub.settle(a, decoded.ID, responseReply(decoded))
	}
}

func (a *attachment) Close() {
	for _, call := range a.hub.release(a) {
		call.deliver(reply{err: contract.ErrNoDesktop})
	}
}

func (a *attachment) ownsTab(
	threadID string,
	tabID string,
) (
	owned bool,
) {
	entry, ok := a.tabs[tabID]
	return ok && entry.threadID == threadID
}

func (a *attachment) tabsOf(threadID string) (
	raws []json.RawMessage,
) {
	for _, entry := range a.tabs {
		if entry.threadID == threadID {
			raws = append(raws, entry.raw)
		}
	}
	return raws
}

func (a *attachment) replaceTabs(items []json.RawMessage) {
	next := make(map[string]tab, len(items))
	for _, raw := range items {
		id, entry, ok := parseTab(raw)
		if ok {
			next[id] = entry
		}
	}
	a.hub.mu.Lock()
	defer a.hub.mu.Unlock()
	a.tabs = next
}
