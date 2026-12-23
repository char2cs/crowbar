package pendingplan

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	pendingIDPrefix   = "crowbar-migration-pending:"
	interruptedReason = "Crowbar upgraded"
)

func pendingOperation(
	now time.Time,
	key string,
	kind pendingKind,
	subject pendingSubject,
) (
	op operation.Operation,
	err error,
) {
	created := operation.Operation{
		ID:            uuid.NewSHA1(uuid.NameSpaceURL, []byte(pendingIDPrefix+key)).String(),
		Kind:          kind.kind,
		Label:         kind.labelOf(subject.name),
		Space:         subject.space,
		Folder:        subject.folder,
		State:         operation.Accepted,
		Items:         []operation.Item{},
		Origin:        event.UserOrigin(),
		Action:        &call.Action{ID: kind.action, Target: subject.target()},
		Consent:       kind.consent,
		ResumeConsent: kind.consent,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	running, err := created.Start(now)
	if err != nil {
		return operation.Operation{}, fmt.Errorf("migration: pending: start %s: %w", key, err)
	}
	op, err = running.Lapse(now, problem.Problem{Code: problem.Timeout, Message: interruptedReason})
	if err != nil {
		return operation.Operation{}, fmt.Errorf("migration: pending: lapse %s: %w", key, err)
	}
	return op, nil
}
