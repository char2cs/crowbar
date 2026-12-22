package survey

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	offMessage      = "%s is off"
	approvalMessage = "%s needs approval in Settings › Extensions"
)

func Refusal(
	standing extension.BootOpStanding,
) error {
	if !standing.On {
		return problem.New(problem.FailedDependency, fmt.Sprintf(offMessage, standing.Name))
	}
	if !standing.Approved {
		return problem.New(problem.Forbidden, fmt.Sprintf(approvalMessage, standing.Name))
	}
	return nil
}
