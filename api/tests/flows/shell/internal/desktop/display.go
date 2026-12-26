package desktop

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/wire"
)

const (
	displayFD     = 3
	displayPrefix = ":"
)

var ErrDisplayExited = errors.New("shell: virtual display exited before it was ready")

type Display struct {
	cmd    *exec.Cmd
	name   string
	exited chan struct{}
	result error
}

func StartDisplay(
	ctx context.Context,
	binary string,
	screen string,
) (
	display *Display,
	err error,
) {
	reader, writer, err := os.Pipe()
	if err != nil {
		return nil, fmt.Errorf("start display: %w", err)
	}
	defer func() { err = errors.Join(err, reader.Close()) }()
	cmd := &exec.Cmd{
		Path:       binary,
		Args:       []string{binary, "-displayfd", strconv.Itoa(displayFD), "-screen", "0", screen, "-nolisten", "tcp", "-noreset"},
		ExtraFiles: []*os.File{writer},
	}
	if err = cmd.Start(); err != nil {
		return nil, errors.Join(fmt.Errorf("start display: %w", err), writer.Close())
	}
	display = &Display{cmd: cmd, exited: make(chan struct{})}
	go display.reap()
	if err = writer.Close(); err != nil {
		return nil, errors.Join(fmt.Errorf("start display: %w", err), display.Stop())
	}
	if display.name, err = display.awaitName(ctx, reader); err != nil {
		return nil, errors.Join(err, display.Stop())
	}
	return display, nil
}

func (d *Display) reap() {
	defer close(d.exited)
	d.result = d.cmd.Wait()
}

func (d *Display) awaitName(
	ctx context.Context,
	reader *os.File,
) (
	name string,
	err error,
) {
	type named struct {
		number string
		err    error
	}
	lines := make(chan named, 1)
	go func() {
		line, readErr := bufio.NewReader(reader).ReadString(wire.LineEnd)
		lines <- named{number: strings.TrimSpace(line), err: readErr}
	}()
	select {
	case found := <-lines:
		if found.number == "" {
			return "", errors.Join(ErrDisplayExited, found.err, d.finished(ctx))
		}
		return displayPrefix + found.number, nil
	case <-ctx.Done():
		return "", fmt.Errorf("await display: %w", context.Cause(ctx))
	}
}

func (d *Display) finished(
	ctx context.Context,
) error {
	select {
	case <-d.exited:
		return d.result
	case <-ctx.Done():
		return context.Cause(ctx)
	}
}

func (d *Display) Name() string {
	return d.name
}

func (d *Display) Stop() error {
	err := d.cmd.Process.Signal(syscall.SIGTERM)
	<-d.exited
	if err != nil && !errors.Is(err, os.ErrProcessDone) {
		return fmt.Errorf("stop display: %w", err)
	}
	return nil
}
