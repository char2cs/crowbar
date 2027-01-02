package core

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	internalcaller "github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/caller"
	corechat "github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/core/chat"
	corescope "github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/core/scope"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/core/transcript"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

const (
	toolListFolders  = "list_folders"
	noVisibleFolders = "No visible folders."
	callerMarker     = "* "
	aboveHeading     = "Chats above this one, nearest first:\n"
	chatRowFormat    = "    %s  %s\n"
	labelSeparator   = "  "
	untitledChat     = "(untitled)"
)

func (c *core) listFolders(
	ctx context.Context,
	caller internalcaller.Caller,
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
	return renderAbove(chatsAbove(scope, threads)) + renderFolders(scope, chatsByFolder(scope, threads)), nil
}

func chatsAbove(
	scope corescope.Scope,
	threads []corechat.Thread,
) (
	above []corechat.Thread,
) {
	for _, id := range scope.Above() {
		placement, _ := scope.Placement(id)
		at := slices.IndexFunc(threads, func(member corechat.Thread) bool {
			return member.ID == id.String()
		})
		if at >= 0 && !scope.Sees(placement.Folder) {
			above = append(above, threads[at])
		}
	}
	return above
}

func renderAbove(
	above []corechat.Thread,
) string {
	if len(above) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(aboveHeading)
	for _, chat := range above {
		fmt.Fprintf(&b, chatRowFormat, chat.ID, chatTitle(chat))
	}
	return b.String()
}

func chatsByFolder(
	scope corescope.Scope,
	threads []corechat.Thread,
) (
	out map[string][]corechat.Thread,
) {
	out = map[string][]corechat.Thread{}
	for _, member := range threads {
		placement, placed := scope.Placement(thread.ID(member.ID))
		if placed && scope.Sees(placement.Folder) {
			out[placement.Folder] = append(out[placement.Folder], member)
		}
	}
	return out
}

func renderFolders(
	scope corescope.Scope,
	chats map[string][]corechat.Thread,
) string {
	if len(scope.Visible()) == 0 {
		return noVisibleFolders
	}
	var b strings.Builder
	for _, held := range scope.Visible() {
		if held.ID == scope.CallerFolder().ID {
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
	chat corechat.Thread,
) string {
	if chat.Title == "" {
		return untitledChat
	}
	return strings.ReplaceAll(transcript.NormalizeBreaks(chat.Title), "\n", " ")
}
