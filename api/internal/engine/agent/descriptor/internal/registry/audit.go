package registry

import (
	"context"
	"fmt"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/providerport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/report"
)

func (r *registry) Report(raw []byte) report.Summary {
	return conform.Validate(raw, r.icons)
}

func (r *registry) ValidateAll() (
	[]report.Summary,
	error,
) {
	sources, err := r.listSources()
	if err != nil {
		return nil, err
	}
	var held []byte
	for _, source := range sources {
		held = fmt.Appendf(held, "%q %q %q\n", source.ID, source.Path, source.Raw)
	}
	return parsedOnce(&r.mu, r.audited, held, r.auditing)()
}

func (r *registry) auditing([]byte) func() ([]report.Summary, error) {
	return sync.OnceValues(func() (
		[]report.Summary,
		error,
	) {
		return conform.ValidateAll(r, r.icons)
	})
}

func (r *registry) LogAll(ctx context.Context) {
	conform.LogAll(ctx, r, r.icons)
}

func (r *registry) Conform(
	ctx context.Context,
	factory providerport.Factory,
	raw []byte,
	opts live.Options,
) live.Result {
	return conform.Conform(ctx, factory, raw, opts, r.icons)
}
