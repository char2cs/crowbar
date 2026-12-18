package endpoint

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/client"
)

type Commands interface {
	Run(ctx context.Context, stdin string, args ...string) (client.CLIResult, error)
}
