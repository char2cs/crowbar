package view

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/model/extensionview"
	"github.com/char2cs/crowbar/api/internal/app/model/extensionview/activityview"
	domainhealth "github.com/char2cs/crowbar/api/internal/domain/extension/health"
	"github.com/char2cs/crowbar/api/internal/domain/extension/notice"
	"github.com/char2cs/crowbar/api/internal/domain/tool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const desiredEnabled = "enabled"

type Activity struct {
	Status            []notice.StatusLine
	Facts             notice.Facts
	LeftOutBy         []tool.Limits
	Health            domainhealth.Health
	Grants            []registry.Grant
	KeychainAvailable bool
}

func Apply(
	view *extensionview.View,
	activity Activity,
) {
	for _, line := range activity.Status {
		view.Status = append(view.Status, activityview.StatusLine{Tone: line.Tone, Text: line.Text})
	}
	view.Facts = facts(activity.Facts)
	for _, limit := range activity.LeftOutBy {
		view.LeftOutBy = append(view.LeftOutBy, activityview.AgentLimit{Agent: limit.DisplayName, Extensions: limit.Extensions()})
	}
	view.NeedsKeychain = !activity.KeychainAvailable && slices.ContainsFunc(activity.Grants, secret)
	if view.Desired != desiredEnabled {
		return
	}
	for _, job := range activity.Health.Stopped {
		view.Stopped = append(view.Stopped, activityview.StoppedJob{Name: job.Name, Reason: job.Reason})
	}
	if activity.Health.State != domainhealth.StateCrashed {
		return
	}
	view.State = string(activity.Health.State)
	view.Reason = activity.Health.Reason
}

func facts(
	held notice.Facts,
) (
	shown *activityview.Facts,
) {
	if len(held.Rows) == 0 {
		return nil
	}
	shown = &activityview.Facts{Title: held.Title}
	for _, row := range held.Rows {
		shown.Rows = append(shown.Rows, activityview.Fact{Label: row.Label, Value: row.Value, Tone: row.Tone, Note: row.Note})
	}
	return shown
}

func secret(
	grant registry.Grant,
) bool {
	return grant.Capability == registry.SecretCapability
}
