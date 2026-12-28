package provider

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	providers "github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider"
)

type Deps struct {
	Offers   providers.Offers
	Choices  providers.Choices
	Defaults providers.Level
	Gate     providers.Descriptors
	Live     discovery.Discovery
	Models   interface {
		Forget(id string) error
	}
	Runners interface {
		AwaitUnused(ctx context.Context, providerID string) (used bool, err error)
	}
	Manifest discovery.ManifestFetch
	Records  interface {
		Get(ctx context.Context, id string) (record.Record, error)
	}
	Descriptors supplier.Descriptors
	Slash       discovery.SlashProber
}
