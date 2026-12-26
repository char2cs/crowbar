package providerport

import (
	"time"
)

type HookParser interface {
	ParseHook(
		canonical string,
		payload []byte,
	) error

	ParseTelemetry(
		payload []byte,
		now time.Time,
	) error
}
