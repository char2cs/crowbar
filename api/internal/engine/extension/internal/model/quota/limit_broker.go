package quota

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

const (
	ProcessesPerExtension = 4
	ProcessesTotal        = 16

	DefaultProcessTimeout = 10 * time.Minute
	MaxProcessTimeout     = 30 * time.Minute

	ProcessChildBuffer = 1 * ceiling.Mib
	ProcessCallOutput  = 8 * ceiling.Mib

	FSReadMax = 4 * ceiling.Mib

	DefaultFetchTimeout = 30 * time.Second
	MaxFetchTimeout     = 5 * time.Minute
	FetchBodyMax        = 16 * ceiling.Mib
)
