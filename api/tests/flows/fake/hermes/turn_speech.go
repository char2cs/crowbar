package hermesfake

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func (t *turn) text(
	ctx context.Context,
	action *script.Text,
) error {
	return t.speak(ctx, *action)
}

func (t *turn) echo(
	ctx context.Context,
	action *script.Echo,
) error {
	return t.speak(ctx, script.Text{
		Text:     action.Prefix + t.prompt,
		Chunk:    action.Chunk,
		EveryMS:  action.EveryMS,
		Stream:   action.Stream,
		Complete: action.Complete,
	})
}

func (t *turn) reason(
	ctx context.Context,
	action *script.Text,
) error {
	if err := t.openStep(); err != nil {
		return err
	}
	return t.stream(ctx, eventReasoningDelta, *action)
}

func (t *turn) speak(
	ctx context.Context,
	text script.Text,
) error {
	if err := t.openStep(); err != nil {
		return err
	}
	if err := t.deliver(ctx, text); err != nil {
		return err
	}
	if text.Completes() {
		t.reply = text.Text
	}
	return nil
}

func (t *turn) deliver(
	ctx context.Context,
	text script.Text,
) error {
	if text.Streams() {
		return t.stream(ctx, eventMessageDelta, text)
	}
	if text.Completes() {
		return t.emit(eventMessageInterim, map[string]any{"text": text.Text})
	}
	return nil
}

func (t *turn) stream(
	ctx context.Context,
	kind string,
	text script.Text,
) error {
	for index, piece := range chunks(text.Text, text.Chunk) {
		if err := t.pauseBetween(ctx, index, text.EveryMS); err != nil {
			return err
		}
		if err := t.emit(kind, map[string]any{"text": piece}); err != nil {
			return err
		}
	}
	return nil
}

func (t *turn) pauseBetween(
	ctx context.Context,
	index int,
	ms int,
) error {
	if index == 0 {
		return nil
	}
	return t.pause(ctx, ms)
}

func chunks(
	text string,
	size int,
) (
	pieces []string,
) {
	runes := []rune(text)
	if size <= 0 || len(runes) <= size {
		return []string{text}
	}
	for start := 0; start < len(runes); start += size {
		pieces = append(pieces, string(runes[start:min(start+size, len(runes))]))
	}
	return pieces
}

func (t *turn) sleep(
	ctx context.Context,
	action *script.Sleep,
) error {
	return t.pause(ctx, action.MS)
}

func (t *turn) hang(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

func (t *turn) garbage(
	_ context.Context,
	action *script.Garbage,
) error {
	return t.emit(action.Event, action.Raw)
}

func (t *turn) post(
	_ context.Context,
	action *script.Post,
) error {
	return t.emit(action.Event, action.Body)
}
