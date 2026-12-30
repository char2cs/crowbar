package update

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/loghost/logstatus"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/migration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/offer"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Ports struct {
	Registry    registry.Registry
	Unpacker    bundle.Unpacker
	Offers      offer.Reader
	Upgrade     migration.Upgrade
	StatusLines logstatus.Book
	Logger      *slog.Logger
	Retire      func(ctx context.Context, held *registry.Record, next registry.Offer) error
	Exclusively func(id extension.ID, run func() error) error
	Drain       func(ctx context.Context, id extension.ID) error
	Start       func(ctx context.Context, id extension.ID) error
	Refresh     func(id extension.ID) error
	Reactivate  func(id extension.ID)
	Announce    func(id extension.ID)
	Contain     func(ctx context.Context, held *registry.Record, failure error) error
}
