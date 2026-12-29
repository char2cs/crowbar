package operation

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Operation struct {
	ID            string                `json:"id"`
	Kind          Kind                  `json:"kind"`
	Label         string                `json:"label"`
	Space         string                `json:"space"`
	Folder        string                `json:"folder,omitempty"`
	Thread        thread.ID             `json:"thread,omitempty"`
	State         State                 `json:"state"`
	Items         []Item                `json:"items"`
	Error         *problem.Problem      `json:"error,omitempty"`
	Progress      Progress              `json:"progress,omitzero"`
	Lease         Lease                 `json:"lease"`
	Dismissed     bool                  `json:"dismissed"`
	Version       int                   `json:"version"`
	Origin        event.Origin          `json:"origin"`
	Action        *call.Action          `json:"action,omitempty"`
	Consent       consent.DeleteConsent `json:"consent"`
	ResumeConsent consent.DeleteConsent `json:"resumeConsent"`
	RetryState    json.RawMessage       `json:"retryState,omitempty"`
	Attempt       int                   `json:"attempt"`
	CreatedAt     time.Time             `json:"createdAt"`
	UpdatedAt     time.Time             `json:"updatedAt"`
}

func (o Operation) AttemptKey() idempotency.Key {
	return idempotency.AttemptKey(o.ID, o.Attempt)
}

func (o Operation) Start(
	now time.Time,
) (
	Operation,
	error,
) {
	if o.State != Accepted {
		return o, o.refuse("start")
	}
	o.State = Running
	o.Lease = NewLease(now)
	o.Attempt = 1
	return o.touch(now), nil
}

func (o Operation) Succeed(
	now time.Time,
) (
	Operation,
	error,
) {
	if o.State != Running {
		return o, o.refuse("succeed")
	}
	o.State = Succeeded
	return o.touch(now), nil
}

func (o Operation) Fail(
	now time.Time,
	failure problem.Problem,
) (
	Operation,
	error,
) {
	if !o.State.Open() {
		return o, o.refuse("fail")
	}
	o.State = Failed
	o.Error = &failure
	return o.touch(now), nil
}

func (o Operation) Lapse(
	now time.Time,
	failure problem.Problem,
) (
	Operation,
	error,
) {
	if !o.State.Open() {
		return o, o.refuse("lapse")
	}
	o.Lease = o.Lease.Lapse(failure.Message)
	o.State = Lapsed
	o.Error = &failure
	return o.touch(now), nil
}

func (o Operation) Cancel(
	now time.Time,
) (
	Operation,
	error,
) {
	if !o.State.Open() {
		return o, o.refuse("cancel")
	}
	o.State = Cancelled
	return o.touch(now), nil
}

func (o Operation) Reject(
	now time.Time,
	reason problem.Problem,
) (
	Operation,
	error,
) {
	if !o.State.Open() && !o.State.Retryable() {
		return o, o.refuse("reject")
	}
	o.State = Cancelled
	o.Error = &reason
	return o.touch(now), nil
}

func (o Operation) Rejected() bool {
	return o.State == Cancelled && o.Error != nil
}

func (o Operation) Retry(
	now time.Time,
) (
	Operation,
	error,
) {
	if !o.State.Retryable() {
		return o, o.refuse("retry")
	}
	o.State = Running
	o.Error = nil
	o.Lease = NewLease(now)
	o.Attempt++
	return o.touch(now), nil
}

func (o Operation) touch(
	now time.Time,
) Operation {
	o.Version++
	o.UpdatedAt = now
	return o
}

func (o Operation) refuse(
	verb string,
) error {
	return fmt.Errorf("operation %s: cannot %s while %s: %w", o.ID, verb, o.State, problem.ErrConflict)
}
