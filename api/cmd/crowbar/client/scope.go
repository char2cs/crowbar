package client

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/char2cs/crowbar/api/internal/core/home"
)

func SpaceThreadPath(
	space string,
	suffix string,
) string {
	return "/v1/spaces/" + space + "/threads" + suffix
}

func BindScopeFlags(
	cmd *cobra.Command,
	space *string,
	homeFlag *string,
	host *string,
) {
	cmd.Flags().StringVar(space, "project", "", "space id the chat belongs to")
	cmd.Flags().StringVar(homeFlag, "home", "", "crowbar home this callback must operate against")
	cmd.Flags().StringVar(host, "host", "unix://", "daemon address to dial; the spawn hands over the socket the daemon bound")
}

func ApplyHomeOverride(
	override string,
) error {
	if override == "" {
		return nil
	}
	if err := os.Setenv(home.EnvVar, override); err != nil {
		return fmt.Errorf("set %s: %w", home.EnvVar, err)
	}
	return nil
}
