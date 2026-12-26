package shell

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"syscall"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/engine/reap"
)

const (
	managerCheckProperty = "_NET_SUPPORTING_WM_CHECK"
	managerReadyMarker   = "window id #"
	managerPoll          = 20 * time.Millisecond
	managerLogPattern    = "window-manager-*.log"
)

var (
	ErrManagerExited = errors.New("shell: window manager exited before it was ready")
	errManagerSaid   = errors.New("window manager stderr: ")
)

type WindowManager struct {
	cmd    *exec.Cmd
	exited chan struct{}
	result error
	stop   time.Duration
}

func StartWindowManager(
	ctx context.Context,
	binary string,
	probe string,
	display string,
	bus string,
	env []string,
	stop time.Duration,
) (
	manager *WindowManager,
	err error,
) {
	cmd := &exec.Cmd{
		Path: binary,
		Args: []string{binary},
		Env:  append(slices.Clone(env), envDisplay+"="+display, envBusAddress+"="+bus),
	}
	said, err := os.CreateTemp("", managerLogPattern)
	if err != nil {
		return nil, fmt.Errorf("start window manager: %w", err)
	}
	defer func() { err = errors.Join(err, said.Close(), os.Remove(said.Name())) }()
	cmd.Stderr = said
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err = cmd.Start(); err != nil {
		return nil, fmt.Errorf("start window manager: %w", err)
	}
	manager = &WindowManager{cmd: cmd, exited: make(chan struct{}), stop: stop}
	go manager.reap()
	if err = manager.awaitReady(ctx, probe, display); err != nil {
		return nil, errors.Join(err, manager.Stop(), quoted(said.Name()))
	}
	return manager, nil
}

func quoted(
	log string,
) error {
	said, err := os.ReadFile(filepath.Clean(log))
	if err != nil {
		return fmt.Errorf("read window manager stderr: %w", err)
	}
	return fmt.Errorf("%w%s", errManagerSaid, said)
}

func (m *WindowManager) reap() {
	defer close(m.exited)
	m.result = m.cmd.Wait()
}

func (m *WindowManager) awaitReady(
	ctx context.Context,
	probe string,
	display string,
) error {
	ticker := time.NewTicker(managerPoll)
	defer ticker.Stop()
	for {
		if owned(ctx, probe, display) {
			return nil
		}
		select {
		case <-m.exited:
			return errors.Join(ErrManagerExited, m.result)
		case <-ctx.Done():
			return fmt.Errorf("await window manager: %w", context.Cause(ctx))
		case <-ticker.C:
		}
	}
}

func owned(
	ctx context.Context,
	probe string,
	display string,
) bool {
	cmd := &exec.Cmd{Path: probe, Args: []string{probe, "-display", display, "-root", managerCheckProperty}}
	out, err := output(ctx, cmd)
	return err == nil && bytes.Contains(out, []byte(managerReadyMarker))
}

func (m *WindowManager) Stop() error {
	err := m.cmd.Process.Signal(syscall.SIGTERM)
	if err != nil && !errors.Is(err, os.ErrProcessDone) {
		return fmt.Errorf("stop window manager: %w", err)
	}
	select {
	case <-m.exited:
		return nil
	case <-time.After(m.stop):
	}
	if err = reap.KillGroup(m.cmd.Process.Pid); err != nil {
		return fmt.Errorf("stop window manager: %w", err)
	}
	<-m.exited
	return nil
}
