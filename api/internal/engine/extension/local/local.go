package local

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/declaration"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/incoming"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	queueFailure   = "extension: queue: %w"
	requestFailure = "extension: request uninstall: %w"
	authorFailure  = "extension: author of %s: %w"
)

type Local struct {
	unpacker *bundle.Unpacker
	incoming *incoming.Incoming
	bundles  *bundle.Server
	database string
	logger   *slog.Logger
}

func New(
	home string,
	database string,
	logger *slog.Logger,
) *Local {
	specs := declaration.Decoder(registry.Decode)
	return &Local{
		unpacker: bundle.NewUnpacker(home, specs, nil),
		incoming: incoming.New(home, logger),
		bundles:  bundle.NewServer(home, specs),
		database: database,
		logger:   logger,
	}
}

func (l *Local) Queue(
	ctx context.Context,
	path string,
) (
	queued Queued,
	err error,
) {
	unpacked, err := l.unpacker.Inspect(ctx, path)
	if err != nil {
		return Queued{}, fmt.Errorf(queueFailure, err)
	}
	if _, err = l.unpacker.Receive(path); err != nil {
		return Queued{}, fmt.Errorf(queueFailure, err)
	}
	return Queued{ID: unpacked.ID, Version: unpacked.Version}, nil
}

func (l *Local) RequestUninstall(
	id string,
	version string,
	digest string,
) error {
	if err := l.incoming.Request(incoming.UninstallRequest{ID: id, Version: version, Digest: digest}); err != nil {
		return fmt.Errorf(requestFailure, err)
	}
	return nil
}

func (l *Local) Author(
	id domain.ExtensionID,
) (
	author string,
	err error,
) {
	author, err = l.bundles.Author(id)
	if err != nil {
		return "", fmt.Errorf(authorFailure, id, err)
	}
	return author, nil
}
