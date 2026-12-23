package touch

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/gesture"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/input"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
)

const pasteChord = "mod+v"

func PasteClipboard(
	ctx context.Context,
	session stage.Session,
	paste gesture.StepPaste,
) error {
	if session.Shell.Paste == nil || session.Shell.Keys == nil {
		return fmt.Errorf("paste: %w", desk.ErrNoShell)
	}
	image, err := session.Scope.ExpandText(paste.Image)
	if err != nil {
		return fmt.Errorf("paste: %w", err)
	}
	paste.Image = image
	if err = setClipboard(ctx, session.Shell.Paste, paste); err != nil {
		return err
	}
	return PressKey(ctx, session, pasteChord)
}

func setClipboard(
	ctx context.Context,
	clipboard input.Paste,
	paste gesture.StepPaste,
) error {
	if paste.Image != "" {
		return clipboard.SetImage(ctx, paste.Image)
	}
	return clipboard.SetText(ctx, paste.Text)
}
