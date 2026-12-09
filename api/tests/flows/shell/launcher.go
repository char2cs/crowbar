package shell

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

const (
	screenSize     = "1440x900x24"
	socketFileName = "driver.sock"
	logFileName    = "shell.log"
	envDisplay     = "DISPLAY"
	envSocket      = "CROWBAR_DRIVER_SOCKET"
	envAPIBinary   = "CROWBAR_API_BIN"
	envPanesDir    = "CROWBAR_PANES_DIR"
)

var ErrExitedEarly = errors.New("shell: exited before the driver was ready")

func NewLauncher(
	config Config,
) variant.Launcher {
	return func(
		ctx context.Context,
		_ string,
		home engine.Home,
	) (
		shell variant.Shell,
		stop func(ctx context.Context) error,
		err error,
	) {
		if config.Binary == "" {
			return variant.Shell{}, nil, fmt.Errorf("launch shell: set %s: %w: %w", EnvBinary, variant.ErrSkipped, variant.ErrNoShell)
		}
		display, release, err := openDisplay(ctx, config)
		if err != nil {
			return variant.Shell{}, nil, fmt.Errorf("launch shell: %w", err)
		}
		env := environment(config, home, display)
		instance, err := openInstance(ctx, startShell(config, home, env), config.Timeouts.Stop, release)
		if err != nil {
			return variant.Shell{}, nil, fmt.Errorf("launch shell: %w", err)
		}
		return variant.Shell{
			Keys:        NewKeys(instance),
			Clicks:      NewClicks(instance),
			Drags:       NewDrags(instance),
			Menus:       NewMenus(instance),
			Paste:       NewClipboard(instance),
			Panes:       NewPanes(instance, config.Pane),
			Clock:       NewClock(instance),
			Restarter:   instance,
			Screenshots: screenshotsOf(config, display),
			Snapshots:   NewSnapshots(instance),
		}, instance.Stop, nil
	}
}

func screenshotsOf(
	config Config,
	display string,
) variant.Screenshots {
	if config.Xwd == "" {
		return nil
	}
	return NewScreenshots(config.Xwd, display)
}

func openDisplay(
	ctx context.Context,
	config Config,
) (
	name string,
	release func() error,
	err error,
) {
	if config.Xvfb == "" {
		return "", func() error { return nil }, nil
	}
	display, err := StartDisplay(ctx, config.Xvfb, screenSize)
	if err != nil {
		return "", nil, err
	}
	if config.WM == "" {
		return display.Name(), display.Stop, nil
	}
	manager, err := StartWindowManager(ctx, config.WM, config.Xprop, display.Name())
	if err != nil {
		return "", nil, errors.Join(err, display.Stop())
	}
	return display.Name(), func() error { return errors.Join(manager.Stop(), display.Stop()) }, nil
}

func environment(
	config Config,
	home engine.Home,
	display string,
) []string {
	extra := map[string]string{envSocket: socketPath(home)}
	for key, value := range map[string]string{
		envDisplay:   display,
		envAPIBinary: config.APIBinary,
		envPanesDir:  config.PanesDir,
	} {
		if value != "" {
			extra[key] = value
		}
	}
	maps.Copy(extra, config.Env)
	return home.Env(extra)
}

func socketPath(
	home engine.Home,
) string {
	return filepath.Join(home.Logs, socketFileName)
}

func startShell(
	config Config,
	home engine.Home,
	env []string,
) func(ctx context.Context) (*Process, *Conn, error) {
	return func(
		ctx context.Context,
	) (
		process *Process,
		conn *Conn,
		err error,
	) {
		process, err = StartProcess(ProcessSpec{
			Path: config.Binary,
			Env:  env,
			Dir:  home.Root,
			Log:  filepath.Join(home.Logs, logFileName),
		})
		if err != nil {
			return nil, nil, err
		}
		if conn, err = dialShell(ctx, process, socketPath(home), config.Timeouts); err != nil {
			return nil, nil, errors.Join(err, process.Kill())
		}
		return process, conn, nil
	}
}

func dialShell(
	ctx context.Context,
	process *Process,
	socket string,
	timeouts engine.Timeouts,
) (
	conn *Conn,
	err error,
) {
	ctx, cancel := context.WithTimeout(ctx, timeouts.Ready)
	defer cancel()
	ctx, abandon := context.WithCancelCause(ctx)
	defer abandon(nil)
	go func() {
		select {
		case <-process.Exited():
			abandon(errors.Join(ErrExitedEarly, process.Result()))
		case <-ctx.Done():
		}
	}()
	return Dial(ctx, socket, timeouts.Poll)
}
