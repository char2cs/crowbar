package variant

import (
	"context"
	"fmt"
)

type Keys interface {
	Key(ctx context.Context, chord string) error
	Type(ctx context.Context, text string) error
}

func pressKey(
	ctx context.Context,
	session Session,
	chord string,
) error {
	if session.Shell.Keys == nil {
		return fmt.Errorf("key %q: %w", chord, ErrNoShell)
	}
	return session.Shell.Keys.Key(ctx, chord)
}

func typeText(
	ctx context.Context,
	session Session,
	text string,
) error {
	if session.Shell.Keys == nil {
		return fmt.Errorf("type %q: %w", text, ErrNoShell)
	}
	return session.Shell.Keys.Type(ctx, text)
}
