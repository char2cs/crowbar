package internal

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/adapter"
	adapterstore "github.com/char2cs/crowbar/api/internal/adapter/store"
	crowbarapi "github.com/char2cs/crowbar/api/internal/api"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

func openAPI(
	e env,
	in layers,
) (
	out layers,
	shut closer,
	err error,
) {
	idempotency, err := adapterstore.NewIdempotencyStore(in.adapters.Store(adapter.Client), e.clock)
	if err != nil {
		return layers{}, nil, fmt.Errorf("idempotency: %w", err)
	}
	in.api = crowbarapi.New(apiUseCases(in.app.Usecases), apiAccess(in.app.Access), in.hub, crowbarapi.Options{
		Exposure:           e.exposure,
		Catalogue:          extension.NewCatalogueSource(in.extension),
		DeadLetters:        in.agent.Runners(),
		Idempotency:        idempotency,
		Logs:               e.cfg.logs,
		Perf:               e.perf,
		StaticFS:           e.staticFS,
		PreAuthReadTimeout: preAuthReadTimeout,
		Home:               e.home.Root(),
		Version:            e.version,
		Now:                e.clock.Now,
	})
	return in, nil, nil
}
