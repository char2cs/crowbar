package shell

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/reap"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/desktop"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/input"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/proc"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/view"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/wire"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/observe"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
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
	defaultKeyring = "gnome-keyring-daemon"
	defaultSecrets = "secret-tool"
	envBusAddress  = "DBUS_SESSION_BUS_ADDRESS"
)

var (
	ErrNoSecretTool = errors.New("shell: no secret-tool to fill its keyring")
	ErrExitedEarly  = errors.New("shell: exited before the driver was ready")
	ErrNoBus        = errors.New("shell: no dbus-daemon to give it a session bus")
)

func NewLauncher(
	config Config,
) desk.Launcher {
	return func(
		ctx context.Context,
		launchEnv map[string]string,
		home sandbox.Home,
	) (
		shell desk.Shell,
		stop func(ctx context.Context) error,
		err error,
	) {
		if config.Binary == "" {
			return desk.Shell{}, nil, fmt.Errorf("launch shell: set %s: %w: %w", EnvBinary, verdict.ErrSkipped, desk.ErrNoShell)
		}
		if err = makePrivateDirs(home); err != nil {
			return desk.Shell{}, nil, fmt.Errorf("launch shell: %w", err)
		}
		tag := reap.NewReapTag()
		helpers := helperEnvironment(home, tag)
		bus, releaseBus, err := openBus(ctx, config, helpers)
		if err != nil {
			return desk.Shell{}, nil, fmt.Errorf("launch shell: %w", err)
		}
		if err = fillKeyring(ctx, config, home, bus, helpers); err != nil {
			return desk.Shell{}, nil, errors.Join(fmt.Errorf("launch shell: %w", err), releaseBus())
		}
		display, release, err := openDisplay(ctx, config, bus, helpers)
		if err != nil {
			return desk.Shell{}, nil, abandoned(ctx, tag, config.Timeouts.Stop, errors.Join(fmt.Errorf("launch shell: %w", err), releaseBus()))
		}
		env := environment(config, home, map[string]string{reap.EnvReapTag: tag, envDisplay: display, envBusAddress: bus}, launchEnv)
		log := filepath.Join(home.Logs, logFileName)
		instance, err := desktop.OpenInstance(ctx, startShell(config, home, env), config.Timeouts.Stop, func() error { return errors.Join(releaseBus(), release()) })
		if err != nil {
			return desk.Shell{}, nil, abandoned(ctx, tag, config.Timeouts.Stop, fmt.Errorf("launch shell: %w", err))
		}
		return desk.Shell{
			Keys:        input.NewKeys(instance, config.Timeouts.Poll, config.Timeouts.Ready),
			Clicks:      input.NewClicks(instance, config.Timeouts.Poll, config.Timeouts.Ready),
			Drags:       input.NewDrags(instance, config.Timeouts.Poll, config.Timeouts.Ready),
			Menus:       input.NewMenus(instance),
			Paste:       input.NewClipboard(instance),
			Panes:       view.NewPanes(instance, config.Pane),
			Clock:       view.NewClock(instance),
			Restarter:   instance,
			Screenshots: screenshotsOf(config, display),
			Snapshots:   view.NewSnapshots(instance),
			Supervision: proc.NewSupervision(log, config.Timeouts.Poll, config.Timeouts.Health),
			Log:         log,
		}, leavingNothing(instance.Stop, tag, config.Timeouts.Stop), nil
	}
}

func fillKeyring(
	ctx context.Context,
	config Config,
	home sandbox.Home,
	bus string,
	env []string,
) error {
	secrets, err := desk.Secrets(home)
	if err != nil || len(secrets) == 0 {
		return err
	}
	tool := toolOf(config.Secrets, defaultSecrets)
	if tool == "" {
		return ErrNoSecretTool
	}
	for _, secret := range secrets {
		if err = desktop.StoreSecret(ctx, tool, bus, env, secret.Service, secret.Account, secret.Value); err != nil {
			return err
		}
	}
	return nil
}

func screenshotsOf(
	config Config,
	display string,
) observe.Screenshots {
	xwd := toolOf(config.Xwd, defaultXwd)
	if xwd == "" {
		return nil
	}
	return NewScreenshots(xwd, toolOf(config.Xprop, defaultXprop), display)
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
	env []string,
) (
	name string,
	release func() error,
	err error,
) {
	if config.Xvfb == "" {
		return "", func() error { return nil }, nil
	}
	display, err := desktop.StartDisplay(ctx, config.Xvfb, screenSize)
	if err != nil {
		return "", nil, err
	}
	wm, xprop := toolOf(config.WM, defaultWM), toolOf(config.Xprop, defaultXprop)
	if wm == "" || xprop == "" {
		return display.Name(), display.Stop, nil
	}
	manager, err := StartWindowManager(ctx, wm, xprop, display.Name(), bus, env)
	if err != nil {
		return "", nil, errors.Join(err, display.Stop())
	}
	return display.Name(), func() error { return errors.Join(manager.Stop(), display.Stop()) }, nil
}

func openBus(
	ctx context.Context,
	config Config,
	env []string,
) (
	address string,
	release func() error,
	err error,
) {
	binary := toolOf(config.DBus, defaultDBus)
	if binary == "" {
		return "", nil, fmt.Errorf("%w: set %s or put %s on PATH: %w", ErrNoBus, EnvDBus, defaultDBus, verdict.ErrSkipped)
	}
	bus, err := desktop.StartBus(ctx, binary, env)
	if err != nil {
		return "", nil, err
	}
	keyring := toolOf(config.Keyring, defaultKeyring)
	if keyring == "" {
		return bus.Address(), bus.Stop, nil
	}
	if err = desktop.UnlockKeyring(ctx, keyring, bus.Address(), env); err != nil {
		return "", nil, errors.Join(err, bus.Stop())
	}
	return bus.Address(), bus.Stop, nil
}

func startShell(
	config Config,
	home sandbox.Home,
	env []string,
) func(ctx context.Context) (*proc.Child, wire.Connection, error) {
	return func(
		ctx context.Context,
	) (
		process *proc.Child,
		conn wire.Connection,
		err error,
	) {
		process, err = proc.Start(proc.Spec{
			Path: config.Binary,
			Env:  env,
			Dir:  sandbox.LaunchDir,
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
	process *proc.Child,
	socket string,
	timeouts engine.Timeouts,
) (
	conn wire.Connection,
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
	return wire.Dial(ctx, socket, timeouts.Poll)
}
