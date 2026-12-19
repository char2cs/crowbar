package system

import (
	"github.com/char2cs/crowbar/api/internal/core/perf"
)

type perfData struct {
	Enabled bool          `json:"enabled"`
	Samples []perf.Sample `json:"samples"`
}
