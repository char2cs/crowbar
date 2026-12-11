package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

const (
	toolListFolders  = "list_folders"
	noVisibleFolders = "No visible folders."
	callerMarker     = "* "
	chatRowFormat    = "    %s  %s\n"
	labelSeparator   = "  "
	untitledChat     = "(untitled)"
)

func (c *Core) listFolders(
	ctx context.Context,
	caller DispatchCaller,
	_ json.RawMessage,
) (
	string,
	error,
) {
	scope, err := c.scopeOf(ctx, caller)
	if err != nil {
		return "", fmt.Errorf("mcp: %s: %w", toolListFolders, err)
	}
	threads, err := c.threads.List(ctx, caller.SpaceID)
	if err != nil {
		return "", fmt.Errorf("mcp: %s: threads of space %s: %w", toolListFolders, caller.SpaceID, err)
	}
	return renderFolders(scope, chatsByFolder(scope, threads)), nil
}

func chatsByFolder(
	scope coreScope,
	threads []agent.Thread,
) (
	out map[string][]agent.Thread,
) {
	out = map[string][]agent.Thread{}
	for _, thread := range threads {
		placement, placed := scope.tree.Placement(domain.ThreadID(thread.ID))
		if placed && scope.sees(placement.Folder) {
			out[placement.Folder] = append(out[placement.Folder], thread)
		}
	}
	return out
}

func renderFolders(
	scope coreScope,
	chats map[string][]agent.Thread,
) string {
	if len(scope.visible) == 0 {
		return noVisibleFolders
	}
	var b strings.Builder
	for _, held := range scope.visible {
		if held.ID == scope.caller.Folder.ID {
			b.WriteString(callerMarker)
		}
		b.WriteString(held.ID)
		if held.Style.Label != "" {
			b.WriteString(labelSeparator)
			b.WriteString(held.Style.Label)
		}
		b.WriteString("\n")
		for _, chat := range chats[held.ID] {
			fmt.Fprintf(&b, chatRowFormat, chat.ID, chatTitle(chat))
		}
	}
	return b.String()
}

func chatTitle(
	chat agent.Thread,
) string {
	if chat.Title == "" {
		return untitledChat
	}
	return strings.ReplaceAll(normalizeBreaks(chat.Title), "\n", " ")
}
