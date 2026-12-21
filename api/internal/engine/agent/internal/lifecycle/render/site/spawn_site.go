package site

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/environment"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type SpawnSite interface {
	Resolve(
		record modelrecord.Record,
		runnerID string,
		providerID string,
	) (
		site environment.Paths,
		err error,
	)
}
