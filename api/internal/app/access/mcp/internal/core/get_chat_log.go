package core

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	internalcaller "github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/caller"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/core/argument"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/core/chat"
	corescope "github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/core/scope"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/core/transcript"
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

func (c *core) getChatLog(
	ctx context.Context,
	caller internalcaller.Caller,
	args json.RawMessage,
) (
	string,
	error,
) {
	var in argument.GetChatLogArguments
	if err := decodeArguments(args, &in); err != nil {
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
	window := transcript.Recent(len(turns), in.Offset, in.Limit)
	note := transcript.Note(chatLogTurnsNoun, toolGetChatLog, window)
	if window.Empty() {
		return note, nil
	}
	return note + renderChatLog(turns[window.Start:window.End]), nil
}

func refuseUnreadable(
	scope corescope.Scope,
	chatID string,
) error {
	placement, placed := scope.Placement(thread.ID(chatID))
	if !placed {
		return fmt.Errorf("chat %s: %w", chatID, problem.ErrNotFound)
	}
	if slices.Contains(scope.Above(), thread.ID(chatID)) {
		return nil
	}
	if !scope.Sees(placement.Folder) {
		return corescope.ErrOutOfScope
	}
	if scope.HangsBelowCaller(chatID) {
		return corescope.ErrOwnThread
	}
	return nil
}

func renderChatLog(
	turns []chat.Turn,
) string {
	var b strings.Builder
	for _, turn := range turns {
		fmt.Fprintf(&b, chatLogTurnTemplate,
			turn.Speaker, transcript.IndentBody(transcript.TruncateBody(turn.Body, maxTurnBodyChars), turnBodyIndent))
	}
	return b.String()
}
