package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

const (
	toolSetChatTitle = "set_chat_title"
	titleSourceAgent = "agent"
)

func (c *Core) setChatTitle(
	ctx context.Context,
	caller DispatchCaller,
	args json.RawMessage,
) (
	string,
	error,
) {
	var in coreSetChatTitleArguments
	if err := decodeCoreArguments(args, &in); err != nil {
		return "", err
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return "", fmt.Errorf("mcp: %s: title must not be empty", toolSetChatTitle)
	}
	if err := c.titles.Rename(ctx, caller.ThreadID, title, titleSourceAgent); err != nil {
		return "", fmt.Errorf("mcp: %s: %w", toolSetChatTitle, err)
	}
	return "Chat titled: " + title, nil
}
