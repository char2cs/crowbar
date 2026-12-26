package serve

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/char2cs/crowbar/api/cmd/crowbar/serve/internal/hook"
	"github.com/char2cs/crowbar/api/internal"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/shellenv"
	"github.com/char2cs/crowbar/api/internal/option"
)

func Command(
	staticFS func() (fs.FS, error),
) (
	cmd *cobra.Command,
) {
	var host string
	cmd = &cobra.Command{
		Use:          "serve",
		Short:        "Start the Crowbar daemon",
		SilenceUsage: true,
		RunE: func(
			_ *cobra.Command,
			_ []string,
		) error {
			return start(host, staticFS)
		},
	}
	cmd.Flags().StringVar(&host, "host", "unix://", "listen address: unix://; tcp://127.0.0.1:3737 is local development only — "+
		"plaintext and unauthenticated, never reverse-proxy or port-forward it; a non-loopback tcp:// address opens the device "+
		"listener at start (TLS, paired clients only) and also binds the local socket the daemon's own callbacks and crowbar pair dial; "+
		"device connections can also be switched at runtime from Settings")
	return cmd
}

func start(
	host string,
	staticFS func() (fs.FS, error),
) error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	shellenv.ApplyLoginShellPath(ctx)
	assets, err := staticFS()
	if err != nil {
		return err
	}
	resolved, err := home.Resolve()
	if err != nil {
		return fmt.Errorf("failed to start: %w", err)
	}
	return run(ctx, host, assets, option.WithHomeDir(resolved.Root()), option.WithLogRing(installLogRing()))
}

func run(
	ctx context.Context,
	host string,
	staticFS fs.FS,
	options ...option.Option,
) error {
	hooks := hook.New()
	container, err := internal.New(ctx, host, staticFS, append(options, hooks.Options()...)...)
	if ctx.Err() != nil && errors.Is(err, ctx.Err()) {
		slog.Warn("daemon: boot interrupted", "component", "daemon", "err", err)
		return nil
	}
	if err != nil {
		return explain(fmt.Errorf("failed to start: %w", err))
	}
	teardown := container.Close
	defer teardown()
	slog.Info("daemon: listening", "component", "daemon", "version", container.Version(),
		"host", host, "address", container.Address(), "pid", os.Getpid(), "home", container.Home())
	if halt := container.Halt(); halt != nil {
		slog.Error("daemon: halted", "component", "daemon", "reason", string(halt.Reason),
			"message", halt.Message, "ledger", halt.Ledger, "backup", halt.Backup)
	}
	if err := hooks.AnnounceReady(ctx, os.Stdout, container.Address()); err != nil {
		slog.Warn("daemon: ready line not written", "component", "daemon", "err", err)
	}
	return container.Run(ctx)
}
