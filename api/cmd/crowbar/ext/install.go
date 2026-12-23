package ext

import (
	"cmp"
	"context"
	"net/http"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/cmd/crowbar/ext/internal/transport"
	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/spf13/cobra"
)

const keyPath = "path"

func newInstallCmd() (
	cmd *cobra.Command,
) {
	cmd = &cobra.Command{
		Use:          "install <file> [--json]",
		Short:        "Install an extension package; it arrives off",
		Args:         exactArgs(1),
		SilenceUsage: true,
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			deps, err := newSession(cmd)
			if err != nil {
				return err
			}
			return runInstall(cmd.Context(), deps, args[0])
		},
	}
	cmd.Flags().Bool(flagJSON, false, "print {id, version, state} as JSON")
	return cmd
}

func runInstall(
	ctx context.Context,
	deps session,
	path string,
) error {
	absolute, err := readablePackage(path)
	if err != nil {
		return err
	}
	installed, err := transport.Call[list](ctx, deps.transport, http.MethodPost, extensionsPath, map[string]string{keyPath: absolute})
	if err == nil {
		return reportInstalled(deps, installed)
	}
	if !transport.IsNotRunning(err) {
		return err
	}
	return queueInstall(ctx, deps, absolute)
}

func reportInstalled(
	deps session,
	installed list,
) error {
	version := installed.Version
	if installed.Outcome == string(extension.AwaitingReview) {
		version = installed.StagedVersion
	}
	return deps.report(installed.ID, version, cmp.Or(installed.Outcome, installed.State))
}

func queueInstall(
	ctx context.Context,
	deps session,
	path string,
) error {
	queued, err := deps.local.Queue(ctx, path)
	if err != nil {
		return err
	}
	return deps.report(queued.ID.String(), queued.Version, stateQueued)
}

func readablePackage(
	path string,
) (
	absolute string,
	err error,
) {
	absolute, err = filepath.Abs(path)
	if err != nil {
		return "", usage(err)
	}
	file, err := os.Open(filepath.Clean(absolute))
	if err != nil {
		return "", usage(err)
	}
	if err = file.Close(); err != nil {
		return "", usage(err)
	}
	return absolute, nil
}
