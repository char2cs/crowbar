package variant

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

const pasteChord = "mod+v"

type Paste interface {
	SetText(ctx context.Context, text string) error
	SetImage(ctx context.Context, path string) error
}

func pasteClipboard(
	ctx context.Context,
	session Session,
	paste scenario.StepPaste,
) error {
	if session.Shell.Paste == nil || session.Shell.Keys == nil {
		return fmt.Errorf("paste: %w", ErrNoShell)
	}
	if err := setClipboard(ctx, session.Shell.Paste, paste); err != nil {
		return err
	}
	return pressKey(ctx, session, pasteChord)
}

func setClipboard(
	ctx context.Context,
	clipboard Paste,
	paste scenario.StepPaste,
) error {
	if paste.Image != "" {
		return clipboard.SetImage(ctx, paste.Image)
	}
	return clipboard.SetText(ctx, paste.Text)
}
