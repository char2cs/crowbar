package logstatus

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Status interface {
	Replace(
		ctx context.Context,
		owner extension.ID,
		lines []Line,
	) error
	ReplaceFacts(
		ctx context.Context,
		owner extension.ID,
		facts Facts,
	) error
}
