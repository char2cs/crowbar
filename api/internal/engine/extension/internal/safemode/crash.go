package safemode

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"runtime/debug"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/inflight"
)

const (
	CrashOutputFile     = "engine.crash"
	previousCrashSuffix = ".prev"
)

func StartCrashOutput(
	root *os.Root,
) error {
	err := root.Rename(CrashOutputFile, CrashOutputFile+previousCrashSuffix)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("rotate crash output: %w", err)
	}
	file, err := root.OpenFile(CrashOutputFile, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, inflight.RunFileMode)
	if err != nil {
		return fmt.Errorf("open crash output: %w", err)
	}
	setErr := debug.SetCrashOutput(file, debug.CrashOptions{})
	closeErr := file.Close()
	if err := errors.Join(setErr, closeErr); err != nil {
		return fmt.Errorf("set crash output: %w", err)
	}
	return nil
}
