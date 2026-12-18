package shell

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os/exec"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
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
	defaultXwd     = "xwd"
	defaultWM      = "xfwm4"
	defaultXprop   = "xprop"
	defaultDBus    = "dbus-daemon"
	envBusAddress  = "DBUS_SESSION_BUS_ADDRESS"
)

var (
	ErrExitedEarly = errors.New("shell: exited before the driver was ready")
	ErrNoBus       = errors.New("shell: no dbus-daemon to give it a session bus")
)

func NewLauncher(
	config Config,
) variant.Launcher {
	return func(
		ctx context.Context,
		_ string,
		home sandbox.Home,
	) (
		shell variant.Shell,
		stop func(ctx context.Context) error,
		err error,
	) {
		if config.Binary == "" {
			return variant.Shell{}, nil, fmt.Errorf("launch shell: set %s: %w: %w", EnvBinary, variant.ErrSkipped, variant.ErrNoShell)
		}
		bus, releaseBus, err := openBus(ctx, config)
		if err != nil {
			return variant.Shell{}, nil, fmt.Errorf("launch shell: %w", err)
		}
		display, release, err := openDisplay(ctx, config, bus)
		if err != nil {
			return variant.Shell{}, nil, errors.Join(fmt.Errorf("launch shell: %w", err), releaseBus())
		}
		env := environment(config, home, display, bus)
		instance, err := openInstance(ctx, startShell(config, home, env), config.Timeouts.Stop, func() error { return errors.Join(releaseBus(), release()) })
		if err != nil {
			return variant.Shell{}, nil, fmt.Errorf("launch shell: %w", err)
		}
		return variant.Shell{
			Keys:        NewKeys(instance, config.Timeouts.Poll, config.Timeouts.Ready),
			Clicks:      NewClicks(instance, config.Timeouts.Poll, config.Timeouts.Ready),
			Drags:       NewDrags(instance, config.Timeouts.Poll, config.Timeouts.Ready),
			Menus:       NewMenus(instance),
			Paste:       NewClipboard(instance),
			Panes:       NewPanes(instance, config.Pane),
			Clock:       NewClock(instance),
			Restarter:   instance,
			Screenshots: screenshotsOf(config, display),
			Snapshots:   NewSnapshots(instance),
			Supervision: NewSupervision(filepath.Join(home.Logs, logFileName), config.Timeouts.Poll, config.Timeouts.Health),
		}, instance.Stop, nil
	}
}

func screenshotsOf(
	config Config,
	display string,
) variant.Screenshots {
	xwd := toolOf(config.Xwd, defaultXwd)
	if xwd == "" {
		return nil
	}
	return NewScreenshots(xwd, display)
}

func toolOf(
	configured string,
	fallback string,
) string {
	if configured != "" {
		return configured
	}
	found, err := exec.LookPath(fallback)
	if err != nil {
		return ""
	}
	return found
}

func openDisplay(
	ctx context.Context,
	config Config,
	bus string,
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
	wm, xprop := toolOf(config.WM, defaultWM), toolOf(config.Xprop, defaultXprop)
	if wm == "" || xprop == "" {
		return display.Name(), display.Stop, nil
	}
	manager, err := StartWindowManager(ctx, wm, xprop, display.Name(), bus)
	if err != nil {
		return "", nil, errors.Join(err, display.Stop())
	}
	return display.Name(), func() error { return errors.Join(manager.Stop(), display.Stop()) }, nil
}

func openBus(
	ctx context.Context,
	config Config,
) (
	address string,
	release func() error,
	err error,
) {
	binary := toolOf(config.DBus, defaultDBus)
	if binary == "" {
		return "", nil, fmt.Errorf("%w: set %s or put %s on PATH: %w", ErrNoBus, EnvDBus, defaultDBus, variant.ErrSkipped)
	}
	bus, err := StartBus(ctx, binary)
	if err != nil {
		return "", nil, err
	}
	return bus.Address(), bus.Stop, nil
}

func environment(
	config Config,
	home sandbox.Home,
	display string,
	bus string,
) []string {
	extra := map[string]string{envSocket: socketPath(home)}
	for key, value := range map[string]string{
		envDisplay:    display,
		envBusAddress: bus,
		envAPIBinary:  config.APIBinary,
		envPanesDir:   config.PanesDir,
	} {
		if value != "" {
			extra[key] = value
		}
	}
	maps.Copy(extra, config.Env)
	return home.Env(extra)
}

func socketPath(
	home sandbox.Home,
) string {
	return filepath.Join(home.Logs, socketFileName)
}

func startShell(
	config Config,
	home sandbox.Home,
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
