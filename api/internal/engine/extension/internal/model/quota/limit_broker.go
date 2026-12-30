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

	FSReadMax = 4 * ceiling.Mib

	JobProgramsPerExtension = 8
	JobOutputMax            = 32 * ceiling.Mib
	JobStopGrace            = 10 * time.Second

	DefaultFetchTimeout = 30 * time.Second
	MaxFetchTimeout     = 5 * time.Minute
	FetchBodyMax        = 16 * ceiling.Mib
)
