package conform

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"slices"
	"sync"
	"time"

	"github.com/creack/pty"
)

const (
	maxTermOutput  = 1 << 20
	readChunk      = 32 * 1024
	drainBound     = 2 * time.Second
	closeBound     = 5 * time.Second
	ptyRows        = 40
	ptyCols        = 120
	termEnv        = "TERM=xterm-256color"
	cursorQuery    = "\x1b[6n"
	cursorAnswer   = "\x1b[1;1R"
	deviceQuery    = "\x1b[c"
	deviceAnswer   = "\x1b[?1;2c"
	emptyArgvError = "conform: empty argv"
)

var errEmptyArgv = errors.New(emptyArgvError)

type term struct {
	cmd     *exec.Cmd
	ptmx    *os.File
	filter  screenFilter
	release func() bool

	mu  sync.Mutex
	out bytes.Buffer

	done    chan struct{}
	waitErr error
}

func startTerm(
	ctx context.Context,
	argv []string,
	env []string,
	cwd string,
) (
	t *term,
	err error,
) {
	if len(argv) == 0 {
		return nil, errEmptyArgv
	}
	command, err := newCommand(argv, append(slices.Clone(env), termEnv), cwd)
	if err != nil {
		return nil, err
	}
	ptmx, err := pty.StartWithSize(command, &pty.Winsize{Rows: ptyRows, Cols: ptyCols})
	if err != nil {
		return nil, fmt.Errorf("conform: start %s: %w", argv[0], err)
	}
	t = &term{cmd: command, ptmx: ptmx, filter: newScreenFilter(), done: make(chan struct{}), release: killOnDone(ctx, command)}
	drained := make(chan struct{})
	go t.pump(drained)
	go t.reap(drained)
	return t, nil
}

func (t *term) pump(drained chan<- struct{}) {
	defer close(drained)
	buffer := make([]byte, readChunk)
	for {
		count, err := t.ptmx.Read(buffer)
		if count > 0 {
			t.take(buffer[:count])
		}
		if err != nil {
			return
		}
	}
}

func (t *term) reap(drained <-chan struct{}) {
	err := t.cmd.Wait()
	timer := time.NewTimer(drainBound)
	defer timer.Stop()
	select {
	case <-drained:
	case <-timer.C:
	}
	t.waitErr = err
	close(t.done)
}

func (t *term) take(chunk []byte) {
	if bytes.Contains(chunk, []byte(cursorQuery)) {
		t.reply(cursorAnswer)
	}
	if bytes.Contains(chunk, []byte(deviceQuery)) {
		t.reply(deviceAnswer)
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.out.Len() < maxTermOutput {
		t.out.Write(chunk)
	}
}

func (t *term) reply(answer string) {
	if _, err := t.ptmx.Write([]byte(answer)); err != nil {
		slog.Warn("conform: answer a terminal query", "err", err)
	}
}

func (t *term) text() string {
	t.mu.Lock()
	raw := t.out.String()
	t.mu.Unlock()
	return t.filter.text(raw)
}

func (t *term) send(keys string) error {
	if _, err := t.ptmx.Write([]byte(keys)); err != nil {
		return fmt.Errorf("conform: type into the terminal: %w", err)
	}
	return nil
}

func (t *term) exited(within time.Duration) (
	ended bool,
	code int,
) {
	timer := time.NewTimer(within)
	defer timer.Stop()
	select {
	case <-t.done:
		return true, exitCode(t.waitErr)
	case <-timer.C:
		return false, 0
	}
}

func (t *term) close() {
	t.release()
	if err := killGroup(t.cmd); err != nil {
		slog.Warn("conform: kill the CLI", "err", err)
	}
	timer := time.NewTimer(closeBound)
	defer timer.Stop()
	select {
	case <-t.done:
	case <-timer.C:
	}
	if err := t.ptmx.Close(); err != nil {
		slog.Warn("conform: close the terminal", "err", err)
	}
}
