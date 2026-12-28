package loghost

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type LogStatusBook interface {
	LogStatus
	Lines(
		owner extension.ID,
	) []LogStatusLine
	Facts(
		owner extension.ID,
	) LogFacts
	Clear(
		ctx context.Context,
		owner extension.ID,
	) error
}
