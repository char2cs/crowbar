package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/spf13/cobra"
)

type extList struct {
	ID      string `json:"id"`
	Desired string `json:"desired"`
	State   string `json:"state"`
	Reason  string `json:"reason"`
	Version string `json:"version"`
	Digest  string `json:"digest"`
}

func newExtListCmd() (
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
			deps, err := newExtDeps(cmd)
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
	deps ext,
) error {
	held, err := engineExtensions(ctx, deps)
	if isNotRunning(err) {
		held, err = localExtensions(ctx, deps)
	}
	if err != nil {
		return err
	}
	rows := make([]map[string]string, 0, len(held))
	for _, view := range held {
		rows = append(rows, summary(view.ID, view.Version, stateText(view)))
	}
	return deps.emit.table(deps.out, rows)
}

func engineExtensions(
	ctx context.Context,
	deps ext,
) (
	held []extList,
	err error,
) {
	listed, err := call[struct {
		Extensions []extList `json:"extensions"`
	}](ctx, deps, http.MethodGet, extensionsPath, nil)
	return listed.Extensions, err
}

func localExtensions(
	ctx context.Context,
	deps ext,
) (
	held []extList,
	err error,
) {
	records, err := deps.local.History.Records(ctx)
	if err != nil {
		return nil, err
	}
	for _, record := range records {
		held = append(held, extList{
			ID:      record.ID.String(),
			Desired: string(record.Desired),
			State:   string(record.State),
			Reason:  record.Reason,
			Version: record.Current.Version.String(),
			Digest:  record.Current.Digest,
		})
	}
	return held, nil
}

func stateText(
	view extList,
) string {
	if view.State == stateQueueFailed {
		return fmt.Sprintf("%s: %s", stateQueueFailed, view.Reason)
	}
	return view.State
}
