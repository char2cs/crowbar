package structure

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func openCreation(
	operations []domainoperation.Operation,
	thread domain.ThreadID,
) bool {
	if thread == "" {
		return false
	}
	return slices.ContainsFunc(operations, func(candidate domainoperation.Operation) bool {
		unsettled := candidate.State.Open() || candidate.State.Retryable()
		return candidate.Kind == domainoperation.ThreadCreate && candidate.Thread == thread && unsettled
	})
}

func attemptRunning(
	operations []domainoperation.Operation,
	folder string,
) bool {
	return slices.ContainsFunc(operations, func(candidate domainoperation.Operation) bool {
		return candidate.Folder == folder && candidate.State == domainoperation.Running
	})
}

func failedFor(
	operations []domainoperation.Operation,
	folder string,
) (
	failed domainoperation.Operation,
	found bool,
) {
	for _, candidate := range operations {
		retryable := candidate.Folder == folder && candidate.State.Retryable()
		newer := !found || candidate.UpdatedAt.After(failed.UpdatedAt)
		if retryable && newer {
			failed, found = candidate, true
		}
	}
	return failed, found
}
