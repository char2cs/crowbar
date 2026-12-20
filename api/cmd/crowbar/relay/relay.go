package relay

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/char2cs/crowbar/api/cmd/crowbar/client"
	"github.com/char2cs/crowbar/api/internal/core/ipc"
)

const mcpRelayTimeout = 120 * time.Second

func Command() (cmd *cobra.Command) {
	flags := &relayFlags{}
	cmd = &cobra.Command{
		Use:    "mcp",
		Short:  "Relay MCP stdio traffic to the Crowbar daemon",
		Hidden: true,
		RunE: func(
			cmd *cobra.Command,
			_ []string,
		) error {
			return runMCPCmd(cmd, flags)
		},
	}
	cmd.Flags().StringVar(&flags.relay, "relay", "", "relay id of the session this relay serves")
	cmd.Flags().StringVar(&flags.server, "server", "", "name of the MCP server this relay serves")
	cmd.Flags().StringVar(&flags.tokenFile, "token-file", "", "file holding the runner token minted at spawn")
	cmd.Flags().StringVar(&flags.home, "home", "", "crowbar home this callback must operate against")
	cmd.Flags().StringVar(&flags.host, "host", "unix://", "daemon address to dial; the spawn hands over the socket the daemon bound")
	return cmd
}

func runMCPCmd(
	cmd *cobra.Command,
	flags *relayFlags,
) error {
	if flags.relay == "" || flags.server == "" {
		return errors.New("mcp: --relay and --server are required")
	}
	if err := client.ApplyHomeOverride(flags.home); err != nil {
		return err
	}
	daemon, err := ipc.NewClientWithTimeout(flags.host, mcpRelayTimeout)
	if err != nil {
		return err
	}
	post := func(
		path string,
		body any,
	) (
		int,
		[]byte,
		error,
	) {
		return daemon.PostJSON(context.Background(), path, body)
	}
	token := func() (
		string,
		error,
	) {
		return readRunnerToken(flags.tokenFile)
	}
	return runMCPRelay(cmd.InOrStdin(), cmd.OutOrStdout(), post, mcpPath(flags.relay, flags.server), token)
}

func mcpPath(
	relay string,
	server string,
) string {
	return "/v1/relays/" + relay + "/mcp/" + server
}

func readRunnerToken(
	path string,
) (
	token string,
	err error,
) {
	if path == "" {
		return "", nil
	}
	raw, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return "", fmt.Errorf("mcp: read the runner token: %w", err)
	}
	return strings.TrimSpace(string(raw)), nil
}
