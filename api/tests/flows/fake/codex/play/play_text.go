package play

import (
	"cmp"
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/turn"
	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/wire"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/utter"
)

func PlayText(
	ctx context.Context,
	t *turn.Turn,
	text *utter.Text,
) error {
	return turn.Speak(ctx, t, turn.Speech{
		ID:       text.MessageID,
		Text:     text.Text,
		Phase:    text.Phase,
		Chunk:    text.Chunk,
		EveryMS:  text.EveryMS,
		Stream:   text.Streams(),
		Complete: text.Completes(),
	})
}

func PlayEcho(
	ctx context.Context,
	t *turn.Turn,
	echo *utter.Echo,
) error {
	return turn.Speak(ctx, t, turn.Speech{
		Text:     echo.Prefix + t.Prompt,
		Chunk:    echo.Chunk,
		EveryMS:  echo.EveryMS,
		Stream:   echo.Stream == nil || *echo.Stream,
		Complete: echo.Complete == nil || *echo.Complete,
	})
}

func PlayReason(
	ctx context.Context,
	t *turn.Turn,
	text *utter.Text,
) error {
	id := cmp.Or(text.MessageID, t.NewID())
	if err := t.ItemStarted(reasoningItem(id, nil)); err != nil {
		return err
	}
	if text.Streams() {
		if err := streamReasoning(ctx, t, id, text); err != nil {
			return err
		}
	}
	if !text.Completes() {
		return nil
	}
	return t.ItemCompleted(reasoningItem(id, []any{text.Text}))
}

func streamReasoning(
	ctx context.Context,
	t *turn.Turn,
	id string,
	text *utter.Text,
) error {
	part := map[string]any{"itemId": id, "summaryIndex": 0}
	if err := t.Send(wire.NotifyReasoningPart, part); err != nil {
		return err
	}
	for _, piece := range turn.Chunks(text.Text, turn.OrDefault(text.Chunk, wire.DefaultChunk)) {
		delta := map[string]any{"itemId": id, "delta": piece, "summaryIndex": 0}
		if err := t.Send(wire.NotifyReasoningDelta, delta); err != nil {
			return err
		}
		if err := t.Pause(ctx, turn.OrDefault(text.EveryMS, wire.DefaultEveryMS)); err != nil {
			return err
		}
	}
	return nil
}

func reasoningItem(
	id string,
	summary []any,
) map[string]any {
	if summary == nil {
		summary = []any{}
	}
	return map[string]any{"type": wire.ItemReasoning, "id": id, "summary": summary, "content": []any{}}
}
