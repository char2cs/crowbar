package extension

import (
	"context"
	"log/slog"
)

type Revisions struct {
	extension *Extension
}

func NewRevisions(
	extension *Extension,
) *Revisions {
	return &Revisions{extension: extension}
}

func (r *Revisions) Advance(
	space string,
) uint64 {
	revision, err := r.extension.decorations.Advance(context.Background(), space)
	if err != nil {
		r.extension.logger.Error("extension: advance slot revision", slog.String("space", space), slog.Any("error", err))
		return 0
	}
	return revision
}
