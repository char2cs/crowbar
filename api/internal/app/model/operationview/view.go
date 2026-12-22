package operationview

import (
	"cmp"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
)

type View struct {
	ID         string        `json:"id"`
	Kind       string        `json:"kind"`
	Label      string        `json:"label"`
	Space      string        `json:"spaceId"`
	Folder     string        `json:"folderId,omitempty"`
	Thread     string        `json:"threadId,omitempty"`
	State      string        `json:"state"`
	Items      []ItemView    `json:"items"`
	Error      *ProblemView  `json:"error,omitempty"`
	Progress   *ProgressView `json:"progress,omitempty"`
	LeaseUntil time.Time     `json:"leaseUntil"`
	Dismissed  bool          `json:"dismissed"`
	Version    int           `json:"version"`
	OriginKind string        `json:"originKind"`
	OriginName string        `json:"originName,omitempty"`
	ActionID   string        `json:"actionId,omitempty"`
	Attempt    int           `json:"attempt"`
	CreatedAt  time.Time     `json:"createdAt"`
	UpdatedAt  time.Time     `json:"updatedAt"`
}

func ViewOf(
	source operation.Operation,
) View {
	return View{
		ID:         source.ID,
		Kind:       source.Kind.String(),
		Label:      source.Label,
		Space:      source.Space,
		Folder:     source.Folder,
		Thread:     source.Thread.String(),
		State:      string(source.State),
		Items:      itemViews(source.Items),
		Error:      ProblemViewOf(source.Error),
		Progress:   ProgressViewOf(source.Progress),
		LeaseUntil: source.Lease.Until,
		Dismissed:  source.Dismissed,
		Version:    source.Version,
		OriginKind: source.Origin.Kind(),
		OriginName: source.Origin.Name(),
		ActionID:   actionID(source.Action),
		Attempt:    source.Attempt,
		CreatedAt:  source.CreatedAt,
		UpdatedAt:  source.UpdatedAt,
	}
}

func ViewsOf(
	sources []operation.Operation,
) (
	views []View,
) {
	views = make([]View, 0, len(sources))
	for _, source := range sources {
		views = append(views, ViewOf(source))
	}
	slices.SortFunc(views, compareViews)
	return views
}

func itemViews(
	sources []operation.Item,
) (
	views []ItemView,
) {
	views = make([]ItemView, 0, len(sources))
	for _, source := range sources {
		views = append(views, ItemViewOf(source))
	}
	return views
}

func actionID(
	source *call.Action,
) string {
	if source == nil {
		return ""
	}
	return source.ID
}

func compareViews(
	a View,
	b View,
) int {
	return cmp.Or(a.CreatedAt.Compare(b.CreatedAt), cmp.Compare(a.ID, b.ID))
}
