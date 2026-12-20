package session

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/payload"
	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/wire"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/contract"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/progress"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/sequence"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/utter"
)

const (
	defaultChunk   = 24
	defaultEveryMS = 25
	clearScreen    = "\x1b[2J\x1b[3J\x1b[H"
)

func (t *turn) text(
	ctx context.Context,
	step sequence.Step,
	scope payload.Scope,
) error {
	action := actionOf[utter.Text](step)
	messageID := action.MessageID
	if messageID == "" {
		messageID = fmt.Sprintf("%s-msg-%d", t.id, t.next())
	}
	pieces := []string{action.Text}
	if action.Streams() {
		pieces = chunked(action.Text, orDefault(action.Chunk, defaultChunk))
	}
	for index, piece := range pieces {
		frame := t.wire().MessageDelta
		if action.Completes() && index == len(pieces)-1 {
			frame = t.wire().MessageEnd
		}
		t.relay(ctx, scope, frame(t.id, messageID, index, piece))
		t.screen().Print(piece)
		t.pause(ctx, orDefault(action.EveryMS, defaultEveryMS))
	}
	t.screen().Line("")
	if !scope.Inside() {
		t.lastText = action.Text
	}
	return nil
}

func (t *turn) echo(
	ctx context.Context,
	step sequence.Step,
	scope payload.Scope,
) error {
	action := actionOf[utter.Echo](step)
	spoken := utter.Text{
		Text:     action.Prefix + t.prompt,
		Chunk:    action.Chunk,
		EveryMS:  action.EveryMS,
		Stream:   action.Stream,
		Complete: action.Complete,
	}
	return t.text(ctx, sequence.Step{Kind: contract.KindText, Action: &spoken}, scope)
}

func (t *turn) reason(
	_ context.Context,
	step sequence.Step,
	_ payload.Scope,
) error {
	t.screen().Line(actionOf[utter.Text](step).Text)
	return nil
}

func (t *turn) diff(
	_ context.Context,
	step sequence.Step,
	_ payload.Scope,
) error {
	t.screen().Line(actionOf[utter.Diff](step).Text)
	return nil
}

func (t *turn) plan(
	_ context.Context,
	step sequence.Step,
	_ payload.Scope,
) error {
	action := actionOf[progress.Plan](step)
	t.screen().Line(action.Message)
	for _, item := range action.Steps {
		t.screen().Line("- " + item.Text)
	}
	return nil
}

func (t *turn) paint(
	ctx context.Context,
	step sequence.Step,
	_ payload.Scope,
) error {
	action := actionOf[utter.Screen](step)
	t.screen().Line(action.Text)
	if !action.Wait {
		return nil
	}
	t.session.config.Input.Next(ctx)
	t.screen().Print(clearScreen)
	if action.After != "" {
		t.screen().Line(action.After)
	}
	return ctx.Err()
}

func (t *turn) relay(
	ctx context.Context,
	scope payload.Scope,
	message payload.Payload,
) {
	if scope.Inside() {
		return
	}
	t.emit(ctx, wire.EventMessageDisplay, "", message)
}

func chunked(
	text string,
	width int,
) (
	pieces []string,
) {
	runes := []rune(text)
	if len(runes) == 0 {
		return []string{""}
	}
	for start := 0; start < len(runes); start += width {
		pieces = append(pieces, string(runes[start:min(start+width, len(runes))]))
	}
	return pieces
}

func orDefault(
	value int,
	fallback int,
) int {
	if value > 0 {
		return value
	}
	return fallback
}
