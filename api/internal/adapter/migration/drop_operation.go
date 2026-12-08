package migration

import (
	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const carriedAttempt = 1

func carriedOperation(
	legacy domain.Operation,
) (
	op operation.Operation,
) {
	return operation.Operation{
		ID:            uuid.NewSHA1(uuid.NameSpaceURL, []byte(dropOperationIDPrefix+legacy.ID)).String(),
		Kind:          operation.Kind(legacy.Kind),
		Label:         legacy.Label,
		Space:         legacy.ProjectID,
		Thread:        threadOf(legacy.Subject),
		State:         operation.Failed,
		Items:         carriedItems(legacy.Items),
		Error:         carriedProblem(legacy.Error),
		Version:       legacy.Version,
		Origin:        domain.UserOrigin(),
		Consent:       operation.KeepWorkAtRisk,
		ResumeConsent: operation.KeepWorkAtRisk,
		Attempt:       carriedAttempt,
		CreatedAt:     legacy.CreatedAt,
		UpdatedAt:     legacy.UpdatedAt,
	}
}

func threadOf(
	subject domain.EntityRef,
) (
	thread domain.ThreadID,
) {
	if subject.Kind != domain.EntityChat {
		return ""
	}
	return domain.ThreadID(subject.ID)
}

func carriedItems(
	legacy []domain.OperationItem,
) (
	items []operation.Item,
) {
	items = make([]operation.Item, 0, len(legacy))
	for _, item := range legacy {
		items = append(items, operation.Item{
			ID:    item.Ref.ID,
			Label: item.Label,
			State: operation.State(item.State),
			Error: carriedProblem(item.Error),
		})
	}
	return items
}

func carriedProblem(
	legacy *problem.Problem,
) (
	copied *problem.Problem,
) {
	if legacy == nil {
		return nil
	}
	value := *legacy
	return &value
}
