package spawnlaunch

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	osexec "os/exec"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/procenv"
)

type directProcess struct {
	cmd    *osexec.Cmd
	stdin  io.WriteCloser
	stdout io.ReadCloser
	reap   sync.Once
}

func (p *directProcess) Stdin() io.WriteCloser { return p.stdin }

func (p *directProcess) Stdout() io.ReadCloser { return p.stdout }

func (p *directProcess) Kill() error {
	err := procenv.KillProcessTree(p.cmd.Process)
	p.reap.Do(p.wait)
	if err != nil && !errors.Is(err, os.ErrProcessDone) {
		return fmt.Errorf("agents: kill launched process: %w", err)
	}
	return nil
}

func (p *directProcess) wait() {
	if err := p.cmd.Wait(); err != nil {
		slog.Debug("agents: launched process ended", "err", err)
	}
}
