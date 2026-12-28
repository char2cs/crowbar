package inputline

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	terminalport "github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"
)

type Deps struct {
	Await    func(ctx context.Context, sessionID string, ready func(terminal.ScreenState) bool) error
	Terminal terminalport.Host
	Free     func(d *mapping.AliasDescriptor, screen terminal.ScreenState) bool
	Drafted  func(d *mapping.AliasDescriptor, screen terminal.ScreenState) bool
	Covered  func(d *mapping.AliasDescriptor, screen terminal.ScreenState) bool
	Submit   func(d *mapping.AliasDescriptor) []byte
	Limit    func(ctx context.Context) (context.Context, context.CancelFunc)
}
