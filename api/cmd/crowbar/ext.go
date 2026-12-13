package main

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/char2cs/crowbar/api/internal/core/gateway/transports"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

const (
	extensionsPath    = "/v1/extensions"
	extensionDatabase = "extension.db"
	flagJSON          = "json"
	desiredEnabled    = "enabled"
	stateQueueFailed  = "queue-failed"
	stateQueued       = "queued"
)

var errUsage = errors.New("usage")

type ext struct {
	socket  string
	timeout time.Duration
	local   *extension.Local
	out     io.Writer
	emit    emitter
}

func newExtDeps(
	cmd *cobra.Command,
) (
	deps ext,
	err error,
) {
	socket, err := transports.SocketPath("unix://")
	if err != nil {
		return ext{}, err
	}
	resolved, err := home.Resolve()
	if err != nil {
		return ext{}, fmt.Errorf("ext: %w", err)
	}
	asJSON, err := cmd.Flags().GetBool(flagJSON)
	if err != nil {
		return ext{}, usage(err)
	}
	local := extension.NewLocal(resolved.Root(), filepath.Join(resolved.Store(), extensionDatabase), slog.Default())
	deps = ext{
		socket:  socket,
		timeout: clientTimeout,
		local:   local,
		out:     cmd.OutOrStdout(),
		emit:    textEmitter{local: local},
	}
	if asJSON {
		deps.emit = jsonEmitter{}
	}
	return deps, nil
}

func newExtCmd() (
	cmd *cobra.Command,
) {
	cmd = &cobra.Command{
		Use:          "ext",
		Short:        "Install, uninstall and list extensions",
		SilenceUsage: true,
		Args:         cobra.NoArgs,
	}
	cmd.SetFlagErrorFunc(func(
		_ *cobra.Command,
		err error,
	) error {
		return usage(err)
	})
	cmd.AddCommand(newExtInstallCmd(), newExtUninstallCmd(), newExtListCmd())
	return cmd
}

func exactArgs(
	count int,
) cobra.PositionalArgs {
	return func(
		cmd *cobra.Command,
		args []string,
	) error {
		if err := cobra.ExactArgs(count)(cmd, args); err != nil {
			return usage(err)
		}
		return nil
	}
}
