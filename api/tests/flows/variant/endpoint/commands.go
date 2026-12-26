package endpoint

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/client/cli"
)

type Commands interface {
	Run(ctx context.Context, stdin string, args ...string) (cli.CLIResult, error)
}
