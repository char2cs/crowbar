package loghost

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type LogStatus interface {
	Replace(
		ctx context.Context,
		owner extension.ID,
		lines []LogStatusLine,
	) error
	ReplaceFacts(
		ctx context.Context,
		owner extension.ID,
		facts LogFacts,
	) error
}
