package model

import (
	"cmp"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
)

type OperationView struct {
	ID         string                `json:"id"`
	Kind       string                `json:"kind"`
	Label      string                `json:"label"`
	Space      string                `json:"spaceId"`
	Folder     string                `json:"folderId,omitempty"`
	Thread     string                `json:"threadId,omitempty"`
	State      string                `json:"state"`
	Items      []OperationItemView   `json:"items"`
	Error      *OperationProblemView `json:"error,omitempty"`
	LeaseUntil time.Time             `json:"leaseUntil"`
	Dismissed  bool                  `json:"dismissed"`
	Version    int                   `json:"version"`
	OriginKind string                `json:"originKind"`
	OriginName string                `json:"originName,omitempty"`
	ActionID   string                `json:"actionId,omitempty"`
	Attempt    int                   `json:"attempt"`
	CreatedAt  time.Time             `json:"createdAt"`
	UpdatedAt  time.Time             `json:"updatedAt"`
}

func OperationViewOf(
	source operation.Operation,
) OperationView {
	return OperationView{
		ID:         source.ID,
		Kind:       source.Kind.String(),
		Label:      source.Label,
		Space:      source.Space,
		Folder:     source.Folder,
		Thread:     source.Thread.String(),
		State:      string(source.State),
		Items:      operationItemViews(source.Items),
		Error:      OperationProblemViewOf(source.Error),
		LeaseUntil: source.Lease.Until,
		Dismissed:  source.Dismissed,
		Version:    source.Version,
		OriginKind: source.Origin.Kind(),
		OriginName: source.Origin.Name(),
		ActionID:   operationActionID(source.Action),
		Attempt:    source.Attempt,
		CreatedAt:  source.CreatedAt,
		UpdatedAt:  source.UpdatedAt,
	}
}

func OperationViewsOf(
	sources []operation.Operation,
) (
	views []OperationView,
) {
	views = make([]OperationView, 0, len(sources))
	for _, source := range sources {
		views = append(views, OperationViewOf(source))
	}
	slices.SortFunc(views, compareOperationViews)
	return views
}

func operationItemViews(
	sources []operation.Item,
) (
	views []OperationItemView,
) {
	views = make([]OperationItemView, 0, len(sources))
	for _, source := range sources {
		views = append(views, OperationItemViewOf(source))
	}
	return views
}

func operationActionID(
	source *call.Action,
) string {
	if source == nil {
		return ""
	}
	return source.ID
}

func compareOperationViews(
	a OperationView,
	b OperationView,
) int {
	return cmp.Or(a.CreatedAt.Compare(b.CreatedAt), cmp.Compare(a.ID, b.ID))
}
