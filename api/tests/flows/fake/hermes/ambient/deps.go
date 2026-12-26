package ambient

import (
	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/peer"
)

type Deps struct {
	Sleep Sleeper
	Exit  Exiter
	Spawn peer.Spawner
}
