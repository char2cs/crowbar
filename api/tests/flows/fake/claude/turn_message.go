package main

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

const (
	defaultChunk   = 24
	defaultEveryMS = 25
	clearScreen    = "\x1b[2J\x1b[3J\x1b[H"
)

func (t *turn) text(
	ctx context.Context,
	step script.Step,
	scope Scope,
) error {
	action := actionOf[script.Text](step)
	messageID := action.MessageID
	if messageID == "" {
		messageID = fmt.Sprintf("%s-msg-%d", t.id, t.next())
	}
	pieces := []string{action.Text}
	if action.Streams() {
		pieces = chunked(action.Text, orDefault(action.Chunk, defaultChunk))
	}
	for index, piece := range pieces {
		t.relay(ctx, scope, t.piece(messageID, index, piece, len(pieces)))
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
	step script.Step,
	scope Scope,
) error {
	action := actionOf[script.Echo](step)
	spoken := script.Text{
		Text:    action.Prefix + t.prompt,
		Chunk:   action.Chunk,
		EveryMS: action.EveryMS,
		Stream:  action.Stream,
	}
	return t.text(ctx, script.Step{Kind: script.KindText, Action: &spoken}, scope)
}

func (t *turn) reason(
	_ context.Context,
	step script.Step,
	_ Scope,
) error {
	t.screen().Line(actionOf[script.Text](step).Text)
	return nil
}

func (t *turn) diff(
	_ context.Context,
	step script.Step,
	_ Scope,
) error {
	t.screen().Line(actionOf[script.Diff](step).Text)
	return nil
}

func (t *turn) plan(
	_ context.Context,
	step script.Step,
	_ Scope,
) error {
	action := actionOf[script.Plan](step)
	t.screen().Line(action.Message)
	for _, item := range action.Steps {
		t.screen().Line("- " + item.Text)
	}
	return nil
}

func (t *turn) paint(
	ctx context.Context,
	step script.Step,
	_ Scope,
) error {
	action := actionOf[script.Screen](step)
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

func (t *turn) piece(
	messageID string,
	index int,
	delta string,
	total int,
) Payload {
	if index == total-1 {
		return t.wire().MessageEnd(t.id, messageID, index, delta)
	}
	return t.wire().MessageDelta(t.id, messageID, index, delta)
}

func (t *turn) relay(
	ctx context.Context,
	scope Scope,
	message Payload,
) {
	if scope.Inside() {
		return
	}
	t.emit(ctx, eventMessageDisplay, "", message)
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
