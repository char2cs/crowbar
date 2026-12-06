package codex

import (
	"cmp"
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func playText(
	ctx context.Context,
	t *turn,
	text *script.Text,
) error {
	return speak(ctx, t, speech{
		id:       text.MessageID,
		text:     text.Text,
		phase:    text.Phase,
		chunk:    text.Chunk,
		everyMS:  text.EveryMS,
		stream:   text.Streams(),
		complete: text.Completes(),
	})
}

func playEcho(
	ctx context.Context,
	t *turn,
	echo *script.Echo,
) error {
	return speak(ctx, t, speech{
		text:     echo.Prefix + t.prompt,
		chunk:    echo.Chunk,
		everyMS:  echo.EveryMS,
		stream:   echo.Stream == nil || *echo.Stream,
		complete: echo.Complete == nil || *echo.Complete,
	})
}

func playReason(
	ctx context.Context,
	t *turn,
	text *script.Text,
) error {
	id := cmp.Or(text.MessageID, t.newID())
	if err := t.itemStarted(reasoningItem(id, nil)); err != nil {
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
	return t.itemCompleted(reasoningItem(id, []any{text.Text}))
}

func streamReasoning(
	ctx context.Context,
	t *turn,
	id string,
	text *script.Text,
) error {
	part := map[string]any{"itemId": id, "summaryIndex": 0}
	if err := t.send(notifyReasoningPart, part); err != nil {
		return err
	}
	for _, piece := range chunks(text.Text, orDefault(text.Chunk, defaultChunk)) {
		delta := map[string]any{"itemId": id, "delta": piece, "summaryIndex": 0}
		if err := t.send(notifyReasoningDelta, delta); err != nil {
			return err
		}
		if err := t.pause(ctx, orDefault(text.EveryMS, defaultEveryMS)); err != nil {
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
	return map[string]any{"type": itemReasoning, "id": id, "summary": summary, "content": []any{}}
}
