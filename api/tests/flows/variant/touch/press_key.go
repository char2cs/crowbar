package touch

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
)

func PressKey(
	ctx context.Context,
	session stage.Session,
	chord string,
) error {
	if session.Shell.Keys == nil {
		return fmt.Errorf("key %q: %w", chord, desk.ErrNoShell)
	}
	return session.Shell.Keys.Key(ctx, chord)
}

func TypeText(
	ctx context.Context,
	session stage.Session,
	text string,
) error {
	if session.Shell.Keys == nil {
		return fmt.Errorf("type %q: %w", text, desk.ErrNoShell)
	}
	typed, err := session.Scope.ExpandText(text)
	if err != nil {
		return fmt.Errorf("type %q: %w", text, err)
	}
	return session.Shell.Keys.Type(ctx, typed)
}
