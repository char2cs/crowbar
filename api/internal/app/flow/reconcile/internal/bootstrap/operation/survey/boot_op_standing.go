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
		return refused(standing, problem.FailedDependency, offMessage)
	}
	if !standing.Approved {
		return refused(standing, problem.NeedsApproval, approvalMessage)
	}
	return nil
}

func refused(
	standing extension.BootOpStanding,
	code problem.Code,
	format string,
) error {
	return &problem.Error{
		Code:    code,
		Message: fmt.Sprintf(format, standing.Name),
		Data:    map[string]any{problem.ExtensionDataKey: standing.ID.String()},
	}
}
