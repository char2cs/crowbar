package codex

import (
	"cmp"
	"context"
)

type speech struct {
	id       string
	text     string
	phase    string
	chunk    int
	everyMS  int
	stream   bool
	complete bool
}

func speak(
	ctx context.Context,
	t *turn,
	spoken speech,
) error {
	id := cmp.Or(spoken.id, t.newID())
	if err := t.itemStarted(agentMessage(id, "", spoken.phase)); err != nil {
		return err
	}
	if spoken.stream {
		if err := streamText(ctx, t, notifyMessageDelta, id, spoken); err != nil {
			return err
		}
	}
	t.reply = spoken.text
	if !spoken.complete {
		return nil
	}
	return t.itemCompleted(agentMessage(id, spoken.text, spoken.phase))
}

func streamText(
	ctx context.Context,
	t *turn,
	method string,
	itemID string,
	spoken speech,
) error {
	for _, piece := range chunks(spoken.text, orDefault(spoken.chunk, defaultChunk)) {
		delta := map[string]any{"itemId": itemID, "delta": piece}
		if err := t.send(method, delta); err != nil {
			return err
		}
		if err := t.pause(ctx, orDefault(spoken.everyMS, defaultEveryMS)); err != nil {
			return err
		}
	}
	return nil
}

func agentMessage(
	id string,
	text string,
	phase string,
) map[string]any {
	return map[string]any{
		"type":           itemAgentMessage,
		"id":             id,
		"text":           text,
		"phase":          nilIfEmpty(phase),
		"memoryCitation": nil,
	}
}

func chunks(
	text string,
	size int,
) (
	pieces []string,
) {
	runes := []rune(text)
	pieces = make([]string, 0, len(runes)/size+1)
	for start := 0; start < len(runes); start += size {
		pieces = append(pieces, string(runes[start:min(start+size, len(runes))]))
	}
	return pieces
}

func orDefault(
	value int,
	fallback int,
) int {
	if value <= 0 {
		return fallback
	}
	return value
}
