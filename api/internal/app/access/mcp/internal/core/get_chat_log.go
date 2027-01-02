package core

import (
	"context"
	"encoding/json"
	"fmt"

	internalcaller "github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/caller"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/core/argument"
	corescope "github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/core/scope"
	"github.com/char2cs/crowbar/api/internal/domain/chat/transcript"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

const (
	toolGetChatLog   = "get_chat_log"
	noChatTurnsText  = "This chat has no turns yet."
	chatLogTurnsNoun = "turns"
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
	if err := c.requireReadable(ctx, caller, in.ChatID); err != nil {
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
	return note + transcript.Render(turns[window.Start:window.End]), nil
}

func (c *core) requireReadable(
	ctx context.Context,
	caller internalcaller.Caller,
	chatID string,
) error {
	mentioned, err := c.logs.Mentioned(ctx, caller.ThreadID, chatID)
	if mentioned || err != nil {
		return err
	}
	scope, err := c.scopeOf(ctx, caller)
	if err != nil {
		return err
	}
	return refuseUnreadable(scope, chatID)
}

func refuseUnreadable(
	scope corescope.Scope,
	chatID string,
) error {
	placement, placed := scope.Placement(thread.ID(chatID))
	if !placed {
		return fmt.Errorf("chat %s: %w", chatID, problem.ErrNotFound)
	}
	if !scope.Sees(placement.Folder) {
		return corescope.ErrOutOfScope
	}
	if scope.HangsBelowCaller(chatID) {
		return corescope.ErrOwnThread
	}
	return nil
}
