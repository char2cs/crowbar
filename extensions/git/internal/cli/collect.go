package cli

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/spawn"
)

func collect(
	template string,
	child spawn.Child,
) (
	result Result,
	err error,
) {
	var stdout, stderr strings.Builder
	for {
		chunk, found, readErr := child.Read()
		if readErr != nil {
			child.Kill()
			return Result{}, fmt.Errorf("cli: read %s: %w", template, readErr)
		}
		if !found {
			break
		}
		sink := &stdout
		if chunk.Stderr {
			sink = &stderr
		}
		sink.Write(chunk.Data)
	}
	exit, err := child.Wait()
	if err != nil {
		return Result{}, fmt.Errorf("cli: wait %s: %w", template, err)
	}
	return Result{Stdout: stdout.String(), Stderr: stderr.String(), ExitCode: int(exit)}, nil
}
