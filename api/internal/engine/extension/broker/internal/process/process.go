package process

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/orphan"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/redact"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/slot"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/stream"
)

type Process interface {
	Read(ctx context.Context) (chunk stream.Chunk, err error)
	Wait(ctx context.Context) (code int, err error)
	Drop()
}

func New(
	programs resolver,
	env []string,
	limits launch.Limits,
	timer clock.Source,
	runDir string,
	log *slog.Logger,
) (
	runner Runner,
	err error,
) {
	masker, err := redact.New()
	if err != nil {
		return nil, err
	}
	records, err := orphan.NewStore(runDir)
	if err != nil {
		return nil, err
	}
	return &launcher{
		programs: programs,
		env:      env,
		limits:   limits,
		clock:    clock.New(timer),
		source:   timer,
		log:      log,
		slots:    slot.NewTable(limits.PerOwner, limits.Total),
		redactor: masker,
		records:  records,
		live:     make(map[*child]struct{}),
	}, nil
}
