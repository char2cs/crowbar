package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

const (
	toolGetChatLog      = "get_chat_log"
	noChatTurnsText     = "This chat has no turns yet."
	maxTurnBodyChars    = 800
	turnBodyIndent      = "  "
	chatLogTurnsNoun    = "turns"
	chatLogTurnTemplate = "%s: %s\n\n"
)

func (c *Core) getChatLog(
	ctx context.Context,
	caller DispatchCaller,
	args json.RawMessage,
) (
	string,
	error,
) {
	var in coreGetChatLogArguments
	if err := decodeCoreArguments(args, &in); err != nil {
		return "", err
	}
	scope, err := c.scopeOf(ctx, caller)
	if err != nil {
		return "", fmt.Errorf("mcp: %s: %w", toolGetChatLog, err)
	}
	if err := refuseUnreadable(scope, in.ChatID); err != nil {
		return "", fmt.Errorf("mcp: %s: %w", toolGetChatLog, err)
	}
	turns, err := c.logs.ReadChatLog(ctx, in.ChatID)
	if err != nil {
		return "", fmt.Errorf("mcp: %s: %w", toolGetChatLog, err)
	}
	if len(turns) == 0 {
		return noChatTurnsText, nil
	}
	window := recentWindow(len(turns), in.Offset, in.Limit)
	note := recentNote(chatLogTurnsNoun, toolGetChatLog, window)
	if window.empty() {
		return note, nil
	}
	return note + renderChatLog(turns[window.start:window.end]), nil
}

func refuseUnreadable(
	scope coreScope,
	chatID string,
) error {
	placement, placed := scope.tree.Placement(thread.ID(chatID))
	if !placed {
		return fmt.Errorf("chat %s: %w", chatID, problem.ErrNotFound)
	}
	if !scope.sees(placement.Folder) {
		return ErrOutOfScope
	}
	if scope.hangsBelowCaller(chatID) {
		return ErrOwnThread
	}
	return nil
}

func renderChatLog(
	turns []CoreChatTurn,
) string {
	var b strings.Builder
	for _, turn := range turns {
		fmt.Fprintf(&b, chatLogTurnTemplate,
			turn.Speaker, indentBody(truncateBody(turn.Body, maxTurnBodyChars), turnBodyIndent))
	}
	return b.String()
}
