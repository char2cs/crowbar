package thread

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/client"
)

const (
	threadKind = "thread"
	pending    = "pending"
	ready      = "ready"
	backlog    = 1024
)

type sighting struct {
	thread string
	state  string
	at     time.Time
}

type threadFrame struct {
	Kind string          `json:"kind"`
	ID   string          `json:"id"`
	Data json.RawMessage `json:"data"`
}

func follow(
	ctx context.Context,
	stream *client.Stream,
) (
	seen chan sighting,
) {
	seen = make(chan sighting, backlog)
	go func() {
		defer close(seen)
		forward(ctx, stream, seen)
	}()
	return seen
}

func forward(
	ctx context.Context,
	stream *client.Stream,
	seen chan<- sighting,
) {
	deadline, _ := ctx.Deadline()
	for {
		frame, err := stream.Read(ctx, deadline)
		if err != nil {
			return
		}
		held, found := sightingOf(frame.Raw, time.Now())
		if !found {
			continue
		}
		select {
		case seen <- held:
		case <-ctx.Done():
			return
		}
	}
}

func sightingOf(
	raw []byte,
	at time.Time,
) (
	held sighting,
	found bool,
) {
	var frame threadFrame
	if err := json.Unmarshal(raw, &frame); err != nil || frame.Kind != threadKind {
		return sighting{}, false
	}
	var data struct {
		State string `json:"state"`
	}
	if err := json.Unmarshal(frame.Data, &data); err != nil {
		return sighting{}, false
	}
	return sighting{thread: frame.ID, state: data.State, at: at}, true
}

func awaitShown(
	ctx context.Context,
	seen <-chan sighting,
	thread string,
) (
	at time.Time,
	err error,
) {
	for {
		held, waitErr := next(ctx, seen)
		if waitErr != nil {
			return time.Time{}, fmt.Errorf("await the first frame of %s: %w", thread, waitErr)
		}
		shows := held.state == pending || held.state == ready
		ours := held.thread == thread && shows
		if ours {
			return held.at, nil
		}
	}
}

func next(
	ctx context.Context,
	seen <-chan sighting,
) (
	held sighting,
	err error,
) {
	select {
	case held, open := <-seen:
		if !open {
			return sighting{}, errStreamEnded
		}
		return held, nil
	case <-ctx.Done():
		return sighting{}, context.Cause(ctx)
	}
}
