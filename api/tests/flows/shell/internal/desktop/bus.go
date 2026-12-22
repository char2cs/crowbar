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

const busFD = 3

var ErrBusExited = errors.New("shell: session bus exited before it was ready")

type Bus struct {
	cmd     *exec.Cmd
	address string
	exited  chan struct{}
	result  error
}

func StartBus(
	ctx context.Context,
	binary string,
	env []string,
) (
	bus *Bus,
	err error,
) {
	reader, writer, err := os.Pipe()
	if err != nil {
		return nil, fmt.Errorf("start bus: %w", err)
	}
	defer func() { err = errors.Join(err, reader.Close()) }()
	cmd := &exec.Cmd{
		Path:        binary,
		Args:        []string{binary, "--session", "--nofork", "--print-address=" + strconv.Itoa(busFD)},
		Env:         env,
		ExtraFiles:  []*os.File{writer},
		SysProcAttr: dieWithShell(),
	}
	if err = cmd.Start(); err != nil {
		return nil, errors.Join(fmt.Errorf("start bus: %w", err), writer.Close())
	}
	bus = &Bus{cmd: cmd, exited: make(chan struct{})}
	go bus.reap()
	if err = writer.Close(); err != nil {
		return nil, errors.Join(fmt.Errorf("start bus: %w", err), bus.Stop())
	}
	if bus.address, err = bus.awaitAddress(ctx, reader); err != nil {
		return nil, errors.Join(err, bus.Stop())
	}
	return bus, nil
}

func (b *Bus) reap() {
	defer close(b.exited)
	b.result = b.cmd.Wait()
}

func (b *Bus) awaitAddress(
	ctx context.Context,
	reader *os.File,
) (
	address string,
	err error,
) {
	type printed struct {
		address string
		err     error
	}
	lines := make(chan printed, 1)
	go func() {
		line, readErr := bufio.NewReader(reader).ReadString(wire.LineEnd)
		lines <- printed{address: strings.TrimSpace(line), err: readErr}
	}()
	select {
	case found := <-lines:
		if found.address == "" {
			return "", errors.Join(ErrBusExited, found.err, b.finished(ctx))
		}
		return found.address, nil
	case <-ctx.Done():
		return "", fmt.Errorf("await bus: %w", context.Cause(ctx))
	}
}

func (b *Bus) finished(
	ctx context.Context,
) error {
	select {
	case <-b.exited:
		return b.result
	case <-ctx.Done():
		return context.Cause(ctx)
	}
}

func (b *Bus) Address() string {
	return b.address
}

func (b *Bus) Stop() error {
	err := b.cmd.Process.Signal(syscall.SIGTERM)
	<-b.exited
	if err != nil && !errors.Is(err, os.ErrProcessDone) {
		return fmt.Errorf("stop bus: %w", err)
	}
	return nil
}
