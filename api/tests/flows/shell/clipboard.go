package shell

import (
	"context"
	"fmt"
)

const (
	opClipboardSet = "clipboard.set"
	fieldImage     = "image"
)

type Clipboard struct {
	driver caller
}

func NewClipboard(
	driver caller,
) Clipboard {
	return Clipboard{driver: driver}
}

func (c Clipboard) SetText(
	ctx context.Context,
	text string,
) error {
	if _, err := c.driver.Call(ctx, opClipboardSet, map[string]any{fieldText: text}); err != nil {
		return fmt.Errorf("set clipboard text: %w", err)
	}
	return nil
}

func (c Clipboard) SetImage(
	ctx context.Context,
	path string,
) error {
	if _, err := c.driver.Call(ctx, opClipboardSet, map[string]any{fieldImage: path}); err != nil {
		return fmt.Errorf("set clipboard image %q: %w", path, err)
	}
	return nil
}
