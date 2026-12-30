package ext

import (
	"context"
	"fmt"
	"net/http"

	"github.com/char2cs/crowbar/api/cmd/crowbar/ext/internal/output"
	"github.com/char2cs/crowbar/api/cmd/crowbar/ext/internal/transport"

	"github.com/spf13/cobra"
)

type list struct {
	ID            string `json:"id"`
	Desired       string `json:"desired"`
	State         string `json:"state"`
	Reason        string `json:"reason"`
	Version       string `json:"version"`
	Digest        string `json:"digest"`
	Outcome       string `json:"outcome"`
	StagedVersion string `json:"stagedVersion"`
	Bundled       bool   `json:"bundled,omitempty"`
}

func newListCmd() (
	cmd *cobra.Command,
) {
	cmd = &cobra.Command{
		Use:          "list [--json]",
		Short:        "List installed extensions: id, version, author, state",
		Args:         exactArgs(0),
		SilenceUsage: true,
		RunE: func(
			cmd *cobra.Command,
			_ []string,
		) error {
			deps, err := newSession(cmd)
			if err != nil {
				return err
			}
			return runList(cmd.Context(), deps)
		},
	}
	cmd.Flags().Bool(flagJSON, false, "print [{id, version, state}] as JSON")
	return cmd
}

func runList(
	ctx context.Context,
	deps session,
) error {
	held, err := engineExtensions(ctx, deps)
	if transport.IsNotRunning(err) {
		held, err = localExtensions(ctx, deps)
	}
	if err != nil {
		return err
	}
	rows := make([]map[string]string, 0, len(held))
	for _, view := range held {
		rows = append(rows, output.Summary(view.ID, view.Version, stateText(view)))
	}
	return deps.emit.Table(deps.out, rows)
}

func engineExtensions(
	ctx context.Context,
	deps session,
) (
	held []list,
	err error,
) {
	listed, err := transport.Call[struct {
		Extensions []list `json:"extensions"`
	}](ctx, deps.transport, http.MethodGet, extensionsPath, nil)
	return listed.Extensions, err
}

func localExtensions(
	ctx context.Context,
	deps session,
) (
	held []list,
	err error,
) {
	records, err := deps.local.Records(ctx)
	if err != nil {
		return nil, err
	}
	for _, record := range records {
		held = append(held, list{
			ID:      record.ID.String(),
			Desired: string(record.Desired),
			State:   string(record.State),
			Reason:  record.Reason,
			Version: record.Current.Version.String(),
			Digest:  record.Current.Digest,
			Bundled: record.Bundled,
		})
	}
	return held, nil
}

func stateText(
	view list,
) string {
	if view.State == stateQueueFailed {
		return fmt.Sprintf("%s: %s", stateQueueFailed, view.Reason)
	}
	return view.State
}
