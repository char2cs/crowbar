package job

import (
	"math"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/family"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/job/internal/program"
	brokernet "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/net"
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
	streamer brokernet.Streamer,
	timer clock.Source,
) (
	worker Worker,
) {
	return &crew{
		env:      env,
		resolver: programs,
		runner:   program.New(records, family.Members, timer, quota.JobStopGrace),
		secrets:  secrets,
		shelf:    shelf,
		streamer: streamer,
		timer:    timer,
		slots:    slot.NewTable(quota.JobProgramsPerExtension, math.MaxInt),
	}
}
