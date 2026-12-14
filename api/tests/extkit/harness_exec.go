package extkit

import (
	"context"
	"errors"
	"os/exec"
)

func execute(
	ctx context.Context,
	cmd *exec.Cmd,
) error {
	if err := cmd.Start(); err != nil {
		return err
	}
	waited := make(chan error, 1)
	go func() { waited <- cmd.Wait() }()
	select {
	case err := <-waited:
		return err
	case <-ctx.Done():
		return errors.Join(ctx.Err(), cmd.Process.Kill(), <-waited)
	}
}
