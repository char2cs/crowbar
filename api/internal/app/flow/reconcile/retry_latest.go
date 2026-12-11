package reconcile

import (
	"slices"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func latestAttempt(
	operations []domainoperation.Operation,
	held domainfolder.Folder,
) (
	latest *domainoperation.Operation,
	err error,
) {
	var failures []domainoperation.Operation
	for _, op := range operations {
		if !names(op, held) {
			continue
		}
		if op.Kind == domainoperation.ThreadCreate {
			if op.State.Open() || op.State.Retryable() {
				return nil, ErrRetryThread
			}
			continue
		}
		failures = append(failures, op)
	}
	if len(failures) == 0 {
		return nil, nil
	}
	last := slices.MaxFunc(failures, func(a domainoperation.Operation, b domainoperation.Operation) int {
		return a.UpdatedAt.Compare(b.UpdatedAt)
	})
	if err = refusalFor(last); err != nil || !last.State.Retryable() {
		return nil, err
	}
	return &last, nil
}

func names(
	op domainoperation.Operation,
	held domainfolder.Folder,
) bool {
	onThread := held.ForThread() != "" && op.Thread == held.ForThread()
	return op.Folder == held.ID || onThread
}

func refusalFor(
	op domainoperation.Operation,
) error {
	switch {
	case isRemoval(op):
		return ErrRetryRemoval
	case op.State == domainoperation.Cancelled:
		return ErrRetryCancelled
	case op.State.Open():
		return ErrRetryRunning
	default:
		return nil
	}
}
