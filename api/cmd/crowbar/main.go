package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/char2cs/crowbar/api/cmd/crowbar/descriptor"
	"github.com/char2cs/crowbar/api/cmd/crowbar/ext"
	"github.com/char2cs/crowbar/api/cmd/crowbar/pair"
	"github.com/char2cs/crowbar/api/cmd/crowbar/paths"
	"github.com/char2cs/crowbar/api/cmd/crowbar/relay"

	"github.com/spf13/cobra"

	"github.com/char2cs/crowbar/api/internal"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/metadata"
	"github.com/char2cs/crowbar/api/internal/core/shellenv"
	"github.com/char2cs/crowbar/api/internal/option"
)

func newRootCmd() (
	root *cobra.Command,
) {
	root = &cobra.Command{
		Use:   "crowbar",
		Short: "Crowbar — self-improving agentic development platform",
	}
	root.AddCommand(newServeCmd(), newVersionCmd(), newHandoffCmd(), relay.Command(), descriptor.Command(), paths.Command(), newMigrateCmd(), pair.Command(), ext.Command())
	return root
}

func newServeCmd() (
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
			return runServe(host)
		},
	}
	cmd.Flags().StringVar(&host, "host", "unix://", "listen address: unix://; tcp://127.0.0.1:3737 is local development only — "+
		"plaintext and unauthenticated, never reverse-proxy or port-forward it; a non-loopback tcp:// address opens the device "+
		"listener at start (TLS, paired clients only) and also binds the local socket the daemon's own callbacks and crowbar pair dial; "+
		"device connections can also be switched at runtime from Settings")
	return cmd
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version",
		RunE: func(
			_ *cobra.Command,
			_ []string,
		) error {
			meta, err := metadata.Load()
			if err != nil {
				return fmt.Errorf("version: %w", err)
			}
			fmt.Println("crowbar " + meta.Version.Number)
			return nil
		},
	}
}

func runServe(
	host string,
) error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	shellenv.ApplyLoginShellPath(ctx)

	staticFS, err := embeddedStaticFS()
	if err != nil {
		return err
	}
	return serve(ctx, host, staticFS, option.WithHomeDir(os.Getenv(home.EnvVar)), option.WithLogRing(installLogRing()))
}

func serve(
	ctx context.Context,
	host string,
	staticFS fs.FS,
	options ...option.Option,
) error {
	clock := newHookClock()
	exit := newHookExit()
	crash := newHookCrash()
	stats := newHookStats()
	options = append(options, clockOptions(clock)...)
	options = append(options, crashOptions(crash)...)
	options = append(options, statsOptions(stats)...)
	container, err := internal.New(ctx, host, staticFS, append(options, commitOptions(exit)...)...)
	if ctx.Err() != nil && errors.Is(err, ctx.Err()) {
		slog.Warn("daemon: boot interrupted", "component", "daemon", "err", err)
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to start: %w", err)
	}
	teardown := container.Close
	defer teardown()

	slog.Info("daemon: listening", "component", "daemon", "version", container.Version(),
		"host", host, "address", container.Address(), "pid", os.Getpid(), "home", container.Home())
	if halt := container.Halt(); halt != nil {
		slog.Error("daemon: halted", "component", "daemon", "reason", string(halt.Reason),
			"message", halt.Message, "ledger", halt.Ledger, "backup", halt.Backup)
	}
	if err := announceReady(ctx, os.Stdout, container.Address(), clock, exit, crash, stats); err != nil {
		slog.Warn("daemon: ready line not written", "component", "daemon", "err", err)
	}
	return container.Run(ctx)
}

func embeddedStaticFS() (
	staticFS fs.FS,
	err error,
) {
	web := embeddedWeb()
	if _, err = web.Open("."); err != nil {
		return nil, nil
	}
	staticFS, err = fs.Sub(web, "web/dist")
	if err != nil {
		return nil, fmt.Errorf("embedded web assets: %w", err)
	}
	return staticFS, nil
}

func main() {
	if err := newRootCmd().Execute(); err != nil {
		os.Exit(ext.ExitCode(err))
	}
}
