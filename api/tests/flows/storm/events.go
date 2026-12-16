package storm

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
)

const (
	captureSuffix   = ".events.jsonl"
	barrierScope    = "chat:"
	barrierEvent    = "closed"
	barrierDeadline = 30 * time.Second
	presenceKind    = "presence"
)

type Feed interface {
	Settle(ctx context.Context) (changes int, err error)
	Close() error
}

type events struct {
	paired  *client.Paired
	stream  *client.Stream
	capture string
	offset  int
}

func openEvents(
	ctx context.Context,
	endpoint client.Endpoint,
	request binding.Request,
	capture string,
	scopes []string,
) (
	feed Feed,
	err error,
) {
	paired := client.Local(endpoint)
	stream, err := client.OpenStream(ctx, paired, request, capture)
	if err != nil {
		paired.Close()
		return nil, fmt.Errorf("open events: %w", err)
	}
	opened := &events{paired: paired, stream: stream, capture: capture}
	for _, scope := range scopes {
		if err = stream.Subscribe(scope); err != nil {
			return nil, errors.Join(fmt.Errorf("open events: %w", err), opened.Close())
		}
	}
	return opened, nil
}

func (e *events) Settle(
	ctx context.Context,
) (
	changes int,
	err error,
) {
	if err = e.stream.Subscribe(barrierScope + uuid.NewString()); err != nil {
		return 0, fmt.Errorf("settle events: %w", err)
	}
	if _, err = e.stream.ReadUntil(ctx, barrierEvent, time.Now().Add(barrierDeadline)); err != nil {
		return 0, fmt.Errorf("settle events: %w", err)
	}
	frames, err := e.unread()
	if err != nil {
		return 0, err
	}
	for _, frame := range frames {
		if changed(frame) {
			changes++
		}
	}
	return changes, nil
}

func (e *events) Close() error {
	e.paired.Close()
	return errors.Join(e.stream.Close(), os.Remove(filepath.Clean(e.capture)))
}

func (e *events) unread() (
	frames []client.Frame,
	err error,
) {
	data, err := os.ReadFile(filepath.Clean(e.capture))
	if err != nil {
		return nil, fmt.Errorf("read events: %w", err)
	}
	fresh := data[e.offset:]
	e.offset = len(data)
	for _, line := range bytes.Split(fresh, []byte{'\n'}) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		frame, parseErr := client.ParseFrame(line)
		if parseErr != nil {
			return nil, fmt.Errorf("read events: %w", parseErr)
		}
		frames = append(frames, frame)
	}
	return frames, nil
}

var changeFrames = []string{"entity", "row", "delta", "signal"}

func changed(
	frame client.Frame,
) bool {
	return slices.Contains(changeFrames, frame.T) && frame.Kind != presenceKind
}
