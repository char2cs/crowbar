package ext

import (
	"github.com/spf13/cobra"
)

const (
	extensionsPath    = "/v1/extensions"
	extensionDatabase = "extension.db"
	flagJSON          = "json"
	desiredEnabled    = "enabled"
	stateQueueFailed  = "queue-failed"
	stateQueued       = "queued"
)

func Command() (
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
	cmd.AddCommand(newInstallCmd(), newUninstallCmd(), newListCmd())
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
