package pair

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/char2cs/crowbar/api/cmd/crowbar/client"
	"github.com/char2cs/crowbar/api/internal/app/usecase/pairing"
	"github.com/char2cs/crowbar/api/internal/core/gateway"
)

func Command() *cobra.Command {
	return &cobra.Command{
		Use:   "pair",
		Short: "Mint a one-time pairing code for connecting a Crowbar client (needs device connections on)",
		RunE: func(
			_ *cobra.Command,
			_ []string,
		) error {
			socket, err := gateway.SocketPath("unix://")
			if err != nil {
				return err
			}
			return runPair(socket, os.Stdout, columnsOf(os.Stdout), drawingFor(os.Getenv))
		},
	}
}

func runPair(
	socket string,
	out io.Writer,
	columns int,
	draw func([]string) string,
) (
	err error,
) {
	got, err := client.PostJSON[mintCodeResponse](socket, "/v1/pair/code")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, `%s
Pairing code    %s
Address         %s
Fingerprint     %s

Enter both in the Crowbar client within %s. The code works once.

`, drawingThatFits(got.Picture, columns, draw), got.Code, strings.Join(got.Addresses, ", "), got.ServerFingerprint, pairing.CodeTTL)
	if err != nil {
		return fmt.Errorf("pair: print the code: %w", err)
	}
	return nil
}
