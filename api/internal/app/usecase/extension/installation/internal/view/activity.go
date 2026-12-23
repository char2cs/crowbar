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
	view.HermesLeftOut = activity.HermesLeftOut
	view.NeedsKeychain = !activity.KeychainAvailable && slices.ContainsFunc(activity.Grants, secret)
	sick := activity.Health.State == domainhealth.StateBackoff || activity.Health.State == domainhealth.StateCrashed
	if view.Desired != desiredEnabled || !sick {
		return
	}
	view.State = string(activity.Health.State)
	view.Reason = activity.Health.Reason
	view.RetryAt = activity.Health.RetryAt
}

func secret(
	grant registry.Grant,
) bool {
	return grant.Capability == registry.SecretCapability
}
