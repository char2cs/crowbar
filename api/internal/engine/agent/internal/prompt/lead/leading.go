package lead

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/chatlog"
)

const (
	handedName = "thread-%s.md"
	toolNote   = "<system-reminder>In the message below, chats/%s is another thread in Crowbar that the user wants you to know about. " +
		"Read it by calling get_chat_log with chatId=%q.</system-reminder>\n\n"
	handedNote = "<system-reminder>In the message below, chats/%s is another thread in Crowbar that the user wants you to know about. " +
		"Its last turns are in this file: %s</system-reminder>\n\n"
)

type leading struct {
	deps Deps
}

func New(
	deps Deps,
) Lead {
	return &leading{deps: deps}
}

func (l *leading) Lead(
	ctx context.Context,
	sending submission.Request[*mapping.AliasDescriptor],
) (
	note string,
	err error,
) {
	ids := submission.Mentions(ctx, sending.Text)
	if len(ids) == 0 {
		return "", nil
	}
	tell, err := l.teller(ctx, sending)
	if err != nil {
		return "", err
	}
	var notes strings.Builder
	for _, id := range ids {
		if err = l.requirePresent(ctx, id); err != nil {
			return "", err
		}
		told, err := tell(ctx, sending.Record.ID, id)
		if err != nil {
			return "", err
		}
		notes.WriteString(told)
	}
	return notes.String(), nil
}

func (l *leading) requirePresent(
	ctx context.Context,
	mentionedID string,
) error {
	_, err := l.deps.Record(ctx, mentionedID)
	if errors.Is(err, record.ErrNotFound) {
		return submission.ErrMentionGone
	}
	if err != nil {
		return fmt.Errorf("prompt: send: mentioned thread %s: %w", mentionedID, err)
	}
	return nil
}

func (l *leading) teller(
	ctx context.Context,
	sending submission.Request[*mapping.AliasDescriptor],
) (
	tell func(ctx context.Context, threadID, mentionedID string) (string, error),
	err error,
) {
	d := sending.Target.Descriptor
	if !d.MCPWire.Supported() {
		return l.hand, nil
	}
	enabled, err := l.deps.MCPEnabled(ctx, d.ID)
	if err != nil {
		return nil, fmt.Errorf("prompt: send: tools of %s: %w", d.ID, err)
	}
	if !enabled {
		return l.hand, nil
	}
	if isCommand(d, sending.Text) {
		return leaveToTheTool, nil
	}
	return pointToTheTool, nil
}

func leaveToTheTool(
	context.Context,
	string,
	string,
) (
	string,
	error,
) {
	return "", nil
}

func pointToTheTool(
	_ context.Context,
	_ string,
	mentionedID string,
) (
	string,
	error,
) {
	return fmt.Sprintf(toolNote, mentionedID, mentionedID), nil
}

func (l *leading) hand(
	ctx context.Context,
	threadID string,
	mentionedID string,
) (
	string,
	error,
) {
	turns, err := l.deps.Logs.ReadChatLog(ctx, mentionedID)
	if err != nil {
		return "", fmt.Errorf("prompt: send: mentioned thread %s: %w", mentionedID, err)
	}
	path, err := l.deps.Keep(threadID, fmt.Sprintf(handedName, mentionedID), []byte(chatlog.Excerpt(turns)))
	if err != nil {
		return "", fmt.Errorf("prompt: send: hand over thread %s: %w", mentionedID, err)
	}
	return fmt.Sprintf(handedNote, mentionedID, path), nil
}

func isCommand(
	d *mapping.AliasDescriptor,
	text string,
) bool {
	submit := d.Presentation.PromptSubmit
	if submit == nil || submit.Type == nil {
		return false
	}
	return slices.ContainsFunc(submit.Type.SkipPrefixes, func(prefix string) bool {
		return strings.HasPrefix(text, prefix)
	})
}
