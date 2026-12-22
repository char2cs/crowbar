package dropplan

import (
	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/entitycount"
	legacyoperation "github.com/char2cs/crowbar/api/internal/adapter/store/legacy/operation"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

const carriedAttempt = 1

func carriedOperation(
	legacy legacyoperation.Operation,
) (
	op operation.Operation,
) {
	return operation.Operation{
		ID:            uuid.NewSHA1(uuid.NameSpaceURL, []byte(entitycount.DropOperationIDPrefix+legacy.ID)).String(),
		Kind:          operation.Kind(legacy.Kind),
		Label:         legacy.Label,
		Space:         legacy.ProjectID,
		Thread:        threadOf(legacy.Subject),
		State:         operation.Failed,
		Items:         carriedItems(legacy.Items),
		Error:         carriedProblem(legacy.Error),
		Version:       legacy.Version,
		Origin:        event.UserOrigin(),
		Consent:       consent.KeepWorkAtRisk,
		ResumeConsent: consent.KeepWorkAtRisk,
		Attempt:       carriedAttempt,
		CreatedAt:     legacy.CreatedAt,
		UpdatedAt:     legacy.UpdatedAt,
	}
}

func threadOf(
	subject legacyoperation.EntityRef,
) (
	thread domainthread.ID,
) {
	if subject.Kind != legacyoperation.EntityChat {
		return ""
	}
	return domainthread.ID(subject.ID)
}

func carriedItems(
	legacy []legacyoperation.Item,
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
