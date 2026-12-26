package ext

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/char2cs/crowbar/api/cmd/crowbar/ext/internal/transport"

	"github.com/spf13/cobra"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	stateNotInstalled = "not-installed"
	stateUninstalled  = "uninstalled"
)

var errAbsent = errors.New("not installed")

func newUninstallCmd() (
	cmd *cobra.Command,
) {
	cmd = &cobra.Command{
		Use:          "uninstall <id> [--json]",
		Short:        "Uninstall an extension that is off",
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
			return runUninstall(cmd.Context(), deps, args[0])
		},
	}
	cmd.Flags().Bool(flagJSON, false, "print {id, version, state} as JSON")
	return cmd
}

func runUninstall(
	ctx context.Context,
	deps session,
	id string,
) error {
	held, err := engineExtensions(ctx, deps)
	if transport.IsNotRunning(err) {
		return queueUninstall(ctx, deps, id)
	}
	if err != nil {
		return err
	}
	found, err := removable(held, id)
	if errors.Is(err, errAbsent) {
		return deps.report(id, "", stateNotInstalled)
	}
	if err != nil {
		return err
	}
	if err = remove(ctx, deps, id); err != nil {
		return err
	}
	return deps.report(id, found.Version, stateUninstalled)
}

func remove(
	ctx context.Context,
	deps session,
	id string,
) error {
	removed, err := transport.Call[struct {
		Notice string `json:"notice"`
	}](ctx, deps.transport, http.MethodDelete, extensionsPath+"/"+url.PathEscape(id), nil)
	if err != nil {
		return err
	}
	if removed.Notice == "" {
		return nil
	}
	if _, err = fmt.Fprintln(deps.warn, removed.Notice); err != nil {
		return fmt.Errorf("ext: print the notice of %s: %w", id, err)
	}
	return nil
}

func queueUninstall(
	ctx context.Context,
	deps session,
	id string,
) error {
	held, err := localExtensions(ctx, deps)
	if err != nil {
		return err
	}
	found, err := removable(held, id)
	if errors.Is(err, errAbsent) {
		return deps.report(id, "", stateNotInstalled)
	}
	if err != nil {
		return err
	}
	if err = deps.local.RequestUninstall(found.ID, found.Version, found.Digest); err != nil {
		return err
	}
	return deps.report(id, found.Version, stateQueued)
}

func removable(
	held []list,
	id string,
) (
	found list,
	err error,
) {
	for _, view := range held {
		if view.ID == id {
			return view, requireRemovable(view)
		}
	}
	return list{}, errAbsent
}

func requireRemovable(
	view list,
) error {
	if view.ID == registry.ReservedID.String() {
		return fmt.Errorf("%w: %s", registry.ErrBundled, view.ID)
	}
	if view.Desired == desiredEnabled {
		return fmt.Errorf("%w: %s", registry.ErrStillOn, view.ID)
	}
	return nil
}
