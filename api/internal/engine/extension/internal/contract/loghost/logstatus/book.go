package logstatus

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Book interface {
	Status
	Lines(
		owner extension.ID,
	) []Line
	Facts(
		owner extension.ID,
	) Facts
	Clear(
		ctx context.Context,
		owner extension.ID,
	) error
}
