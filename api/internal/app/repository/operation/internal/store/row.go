package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

const tableName = "operations"

type row struct {
	ID            string `gorm:"primaryKey"`
	Kind          string
	Label         string
	Space         string `gorm:"index"`
	Folder        string
	Thread        string
	State         string `gorm:"index"`
	Items         string
	Failure       string
	LeaseUntil    time.Time
	LeaseReason   string
	Dismissed     bool
	Version       int
	OriginKind    string
	OriginName    string
	Action        string
	Consent       bool
	ResumeConsent bool
	RetryState    string
	Attempt       int
	Percent       *uint8
	ProgressText  string
	CreatedAt     time.Time `gorm:"autoCreateTime:false"`
	UpdatedAt     time.Time `gorm:"index;autoUpdateTime:false"`
}

func (row) TableName() string {
	return tableName
}

func fromOperation(
	op domainoperation.Operation,
) (
	r row,
	err error,
) {
	items, err := encode(op.Items)
	if err != nil {
		return row{}, fmt.Errorf("items: %w", err)
	}
	failure, err := encodeOptional(op.Error)
	if err != nil {
		return row{}, fmt.Errorf("error: %w", err)
	}
	action, err := encodeOptional(op.Action)
	if err != nil {
		return row{}, fmt.Errorf("action: %w", err)
	}
	return row{
		ID:            op.ID,
		Kind:          op.Kind.String(),
		Label:         op.Label,
		Space:         op.Space,
		Folder:        op.Folder,
		Thread:        op.Thread.String(),
		State:         string(op.State),
		Items:         items,
		Failure:       failure,
		LeaseUntil:    op.Lease.Until,
		LeaseReason:   op.Lease.Reason,
		Dismissed:     op.Dismissed,
		Version:       op.Version,
		OriginKind:    op.Origin.Kind(),
		OriginName:    op.Origin.Name(),
		Action:        action,
		Consent:       bool(op.Consent),
		ResumeConsent: bool(op.ResumeConsent),
		RetryState:    string(op.RetryState),
		Attempt:       op.Attempt,
		Percent:       op.Progress.Percent,
		ProgressText:  op.Progress.Text,
		CreatedAt:     op.CreatedAt,
		UpdatedAt:     op.UpdatedAt,
	}, nil
}

func (r row) toOperation() (
	op domainoperation.Operation,
	err error,
) {
	op = domainoperation.Operation{
		ID:            r.ID,
		Kind:          domainoperation.Kind(r.Kind),
		Label:         r.Label,
		Space:         r.Space,
		Folder:        r.Folder,
		Thread:        thread.ID(r.Thread),
		State:         domainoperation.State(r.State),
		Lease:         domainoperation.Lease{Until: r.LeaseUntil, Reason: r.LeaseReason},
		Dismissed:     r.Dismissed,
		Version:       r.Version,
		Consent:       consent.DeleteConsent(r.Consent),
		ResumeConsent: consent.DeleteConsent(r.ResumeConsent),
		RetryState:    retryStateOf(r.RetryState),
		Attempt:       r.Attempt,
		Progress:      domainoperation.Progress{Percent: r.Percent, Text: r.ProgressText},
		CreatedAt:     r.CreatedAt,
		UpdatedAt:     r.UpdatedAt,
	}
	if err = json.Unmarshal([]byte(r.Items), &op.Items); err != nil {
		return op, fmt.Errorf("items: %w", err)
	}
	if op.Error, err = decodeOptional[problem.Problem](r.Failure); err != nil {
		return op, fmt.Errorf("error: %w", err)
	}
	if op.Action, err = decodeOptional[call.Action](r.Action); err != nil {
		return op, fmt.Errorf("action: %w", err)
	}
	if op.Origin, err = originOf(r); err != nil {
		return op, fmt.Errorf("origin: %w", err)
	}
	return op, nil
}

func originOf(
	r row,
) (
	origin event.Origin,
	err error,
) {
	if r.OriginKind == "" {
		return event.Origin{}, nil
	}
	return event.NewOrigin(r.OriginKind, r.OriginName)
}

func retryStateOf(
	text string,
) json.RawMessage {
	if text == "" {
		return nil
	}
	return json.RawMessage(text)
}

func (t Tx) AppendFact(
	ctx context.Context,
	fact []byte,
) error {
	if err := outbox.Append(ctx, t.rows, fact); err != nil {
		return fmt.Errorf("repository/operation: fact: %w", err)
	}
	return nil
}
