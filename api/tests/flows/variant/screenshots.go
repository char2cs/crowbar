package variant

import (
	"bytes"
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/engine/stage"
)

const (
	screenshotName    = "shell.png"
	screenshotTimeout = 10 * time.Second
)

type Screenshots interface {
	Screenshot(ctx context.Context) ([]byte, error)
}

func keepScreenshot(
	ctx context.Context,
	artifacts stage.Artifacts,
	shell Shell,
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
