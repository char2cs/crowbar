package turn

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/rpc"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/disrupt"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/utter"
)

func (t *Turn) text(
	ctx context.Context,
	action *utter.Text,
) error {
	return t.speak(ctx, *action)
}

func (t *Turn) echo(
	ctx context.Context,
	action *utter.Echo,
) error {
	return t.speak(ctx, utter.Text{
		Text:     action.Prefix + t.Prompt,
		Chunk:    action.Chunk,
		EveryMS:  action.EveryMS,
		Stream:   action.Stream,
		Complete: action.Complete,
	})
}

func (t *Turn) reason(
	ctx context.Context,
	action *utter.Text,
) error {
	if err := t.openStep(); err != nil {
		return err
	}
	return t.stream(ctx, rpc.EventReasoningDelta, *action)
}

func (t *Turn) speak(
	ctx context.Context,
	text utter.Text,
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

func (t *Turn) deliver(
	ctx context.Context,
	text utter.Text,
) error {
	if text.Streams() {
		return t.stream(ctx, rpc.EventMessageDelta, text)
	}
	if text.Completes() {
		return t.emit(rpc.EventMessageInterim, map[string]any{"text": text.Text})
	}
	return nil
}

func (t *Turn) stream(
	ctx context.Context,
	kind string,
	text utter.Text,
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

func (t *Turn) pauseBetween(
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

func (t *Turn) sleep(
	ctx context.Context,
	action *disrupt.Sleep,
) error {
	return t.pause(ctx, action.MS)
}

func (t *Turn) hang(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

func (t *Turn) garbage(
	_ context.Context,
	action *disrupt.Garbage,
) error {
	return t.emit(action.Event, action.Raw)
}

func (t *Turn) post(
	_ context.Context,
	action *utter.Post,
) error {
	return t.emit(action.Event, action.Body)
}
