package job

import (
	"math"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/job/internal/program"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/orphan"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/secret"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/slot"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
)

func New(
	env []string,
	programs resolver,
	records orphan.Store,
	secrets secret.Keychain,
	shelf Shelf,
	timer clock.Source,
) (
	worker Worker,
) {
	return &crew{
		env:      env,
		resolver: programs,
		runner:   program.New(records, timer, quota.JobStopGrace),
		secrets:  secrets,
		shelf:    shelf,
		timer:    timer,
		slots:    slot.NewTable(quota.JobProgramsPerExtension, math.MaxInt),
	}
}
