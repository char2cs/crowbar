package creator

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/placement"
)

type Deps struct {
	Records         Records
	Ledger          ledger.Ledger
	Placement       placement.Placer
	Owners          placement.Owner
	DeclaresFooter  func(ctx context.Context, owner extension.ID) (bool, error)
	RequireProvider func(ctx context.Context, providerID string) error
	SpaceRoot       func(ctx context.Context, spaceID string) (string, error)
	DefaultLevel    func(ctx context.Context) (string, error)
	Levels          func(ctx context.Context, providerID string) ([]string, error)
	Now             func() time.Time
}
