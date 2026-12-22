package core

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	internalcaller "github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/caller"
	coreargs "github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/core/args"
)

const (
	toolSetChatTitle = "set_chat_title"
	titleSourceAgent = "agent"
	chatTitledPrefix = "Chat titled: "
)

func (c *core) setChatTitle(
	ctx context.Context,
	caller internalcaller.Caller,
	args json.RawMessage,
) (
	string,
	error,
) {
	var in coreargs.SetChatTitleArguments
	if err := decodeArguments(args, &in); err != nil {
		return "", err
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return "", fmt.Errorf("mcp: %s: title must not be empty", toolSetChatTitle)
	}
	if err := c.titles.Rename(ctx, caller.ThreadID, title, titleSourceAgent); err != nil {
		return "", fmt.Errorf("mcp: %s: %w", toolSetChatTitle, err)
	}
	return chatTitledPrefix + title, nil
}
