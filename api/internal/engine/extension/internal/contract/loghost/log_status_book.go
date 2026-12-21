package loghost

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type LogStatusBook interface {
	LogStatus
	Lines(
		owner extension.ID,
	) []LogStatusLine
}
