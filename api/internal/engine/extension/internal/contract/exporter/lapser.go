package exporter

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type lapser interface {
	Lapse(
		ctx context.Context,
		id string,
		failure problem.Problem,
	) error
}
