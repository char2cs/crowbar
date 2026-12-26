package look

import (
	"bytes"
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/engine/stage"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
)

const (
	screenshotName    = "shell.png"
	screenshotTimeout = 10 * time.Second
)

func KeepScreenshot(
	ctx context.Context,
	artifacts stage.Artifacts,
	shell desk.Shell,
) error {
	if shell.Screenshots == nil {
		return nil
	}
	shotCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), screenshotTimeout)
	defer cancel()
	png, err := shell.Screenshots.Screenshot(shotCtx)
	if err != nil {
		return fmt.Errorf("keep screenshot: %w", err)
	}
	return artifacts.Keep(screenshotName, bytes.NewReader(png))
}
