package variant

import (
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func shutdownTreatment(
	session Session,
	step string,
) Treatment {
	return faultTreatment(session, step, "shutdown", scenario.FaultRestart)
}
