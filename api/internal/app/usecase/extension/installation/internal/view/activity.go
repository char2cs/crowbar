package view

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/model/extensionview"
	domainhealth "github.com/char2cs/crowbar/api/internal/domain/extension/health"
	"github.com/char2cs/crowbar/api/internal/domain/extension/notice"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const desiredEnabled = "enabled"

type Activity struct {
	Status            []notice.StatusLine
	Facts             notice.Facts
	HermesLeftOut     bool
	Health            domainhealth.Health
	Grants            []registry.Grant
	KeychainAvailable bool
}

func Apply(
	view *extensionview.View,
	activity Activity,
) {
	for _, line := range activity.Status {
		view.Status = append(view.Status, extensionview.StatusLine{Tone: line.Tone, Text: line.Text})
	}
	view.Facts = facts(activity.Facts)
	view.HermesLeftOut = activity.HermesLeftOut
	view.NeedsKeychain = !activity.KeychainAvailable && slices.ContainsFunc(activity.Grants, secret)
	if view.Desired != desiredEnabled {
		return
	}
	for _, job := range activity.Health.Stopped {
		view.Stopped = append(view.Stopped, extensionview.StoppedJob{Name: job.Name, Reason: job.Reason})
	}
	if activity.Health.State != domainhealth.StateCrashed {
		return
	}
	view.State = string(activity.Health.State)
	view.Reason = activity.Health.Reason
}

func facts(
	held notice.Facts,
) *extensionview.Facts {
	if len(held.Rows) == 0 {
		return nil
	}
	shown := &extensionview.Facts{Title: held.Title}
	for _, row := range held.Rows {
		shown.Rows = append(shown.Rows, extensionview.Fact{Label: row.Label, Value: row.Value, Tone: row.Tone, Note: row.Note})
	}
	return shown
}

func secret(
	grant registry.Grant,
) bool {
	return grant.Capability == registry.SecretCapability
}
