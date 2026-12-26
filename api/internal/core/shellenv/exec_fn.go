package shellenv

import (
	"context"
	"os/exec"
)

type ExecFn func(ctx context.Context, name string, args ...string) *exec.Cmd
