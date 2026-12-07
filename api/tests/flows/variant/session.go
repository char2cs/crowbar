package variant

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

type Session struct {
	Version    engine.APIVersion
	Root       string
	Resolver   Resolver
	Link       Link
	Commands   Commands
	Faults     Faults
	Health     Health
	Shell      Shell
	Extensions Extensions
	Keep       func() error
	Close      func(ctx context.Context) error
}
