package treat

import (
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
)

func shutdownTreatment(
	session stage.Session,
	step string,
) Plan {
	return faultTreatment(session, step, "shutdown", condition.FaultRestart)
}
