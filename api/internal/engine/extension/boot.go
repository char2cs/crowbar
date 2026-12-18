package extension

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/declaration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func (e *Extension) Boot(
	ctx context.Context,
) (
	blamed []domain.ExtensionID,
	err error,
) {
	seeded := e.seedBundled(ctx)
	identified := e.registry.IdentifyAll(ctx)
	recovered := e.recoverUpdates(ctx)
	blamed, err = e.safemode.Boot(ctx)
	if err == nil {
		e.keepBlame(blamed)
	}
	return blamed, errors.Join(seeded, identified, recovered, err)
}

func (e *Extension) seedBundled(
	ctx context.Context,
) error {
	installer := bundle.NewBundledUnpacker(e.home, declaration.Decoder(registry.Decode), e.wasm)
	enroller := registry.NewEnroll(e.registry, e.reader, e.clock.Now)
	err := bundle.Seed(ctx, e.home, installer, enroller, e.bundled)
	if err == nil {
		return nil
	}
	e.logger.ErrorContext(ctx, "bundled git not installed", "error", err)
	marked := e.registry.Fail(ctx, bundle.GitID, err.Error())
	return errors.Join(fmt.Errorf("boot: %w", err), marked)
}
