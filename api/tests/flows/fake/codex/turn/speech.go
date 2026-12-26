package turn

import (
	"cmp"
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/wire"
)

type Speech struct {
	ID       string
	Text     string
	Phase    string
	Chunk    int
	EveryMS  int
	Stream   bool
	Complete bool
}

func Speak(
	ctx context.Context,
	t *Turn,
	spoken Speech,
) error {
	id := cmp.Or(spoken.ID, t.NewID())
	if err := t.ItemStarted(agentMessage(id, "", spoken.Phase)); err != nil {
		return err
	}
	if spoken.Stream {
		if err := StreamText(ctx, t, wire.NotifyMessageDelta, id, spoken); err != nil {
			return err
		}
	}
	t.Reply = spoken.Text
	if !spoken.Complete {
		return nil
	}
	return t.ItemCompleted(agentMessage(id, spoken.Text, spoken.Phase))
}

func StreamText(
	ctx context.Context,
	t *Turn,
	method string,
	itemID string,
	spoken Speech,
) error {
	for _, piece := range Chunks(spoken.Text, OrDefault(spoken.Chunk, wire.DefaultChunk)) {
		delta := map[string]any{"itemId": itemID, "delta": piece}
		if err := t.Send(method, delta); err != nil {
			return err
		}
		if err := t.Pause(ctx, OrDefault(spoken.EveryMS, wire.DefaultEveryMS)); err != nil {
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
		"type":           wire.ItemAgentMessage,
		"id":             id,
		"text":           text,
		"phase":          NilIfEmpty(phase),
		"memoryCitation": nil,
	}
}

func Chunks(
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

func OrDefault(
	value int,
	fallback int,
) int {
	if value <= 0 {
		return fallback
	}
	return value
}
