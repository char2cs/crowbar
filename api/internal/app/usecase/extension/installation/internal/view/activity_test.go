package view_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model/extensionview"
	"github.com/char2cs/crowbar/api/internal/app/model/extensionview/activityview"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/installation/internal/view"
	domainhealth "github.com/char2cs/crowbar/api/internal/domain/extension/health"
	"github.com/char2cs/crowbar/api/internal/domain/extension/notice"
	"github.com/char2cs/crowbar/api/internal/domain/tool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func held(
	desired string,
) extensionview.View {
	return extensionview.View{Desired: desired, State: "idle", Reason: "recorded"}
}

func unchanged(
	*extensionview.View,
) {
}

func TestApplyShowsWhatTheExtensionDoes(t *testing.T) {
	t.Parallel()
	jobOff := domainhealth.Health{State: domainhealth.StateHealthy, Stopped: []domainhealth.StoppedJob{{Name: "fs.changed in /one", Reason: "out of CPU time"}}}
	crashed := domainhealth.Health{State: domainhealth.StateCrashed, Reason: "gave up"}
	secret := []registry.Grant{{Capability: registry.SecretCapability}}
	other := []registry.Grant{{Capability: "mcp"}}
	tests := []struct {
		name     string
		desired  string
		activity view.Activity
		want     func(v *extensionview.View)
	}{
		{name: "nothing to show", desired: "enabled", activity: view.Activity{KeychainAvailable: true}, want: unchanged},
		{
			name:     "status lines",
			desired:  "enabled",
			activity: view.Activity{Status: []notice.StatusLine{{Tone: "warn", Text: "slow"}}},
			want: func(v *extensionview.View) {
				v.Status = []activityview.StatusLine{{Tone: "warn", Text: "slow"}}
			},
		},
		{
			name:    "facts",
			desired: "enabled",
			activity: view.Activity{Facts: notice.Facts{Title: "Programs", Rows: []notice.Fact{
				{Label: "Git", Value: "2.54.0", Tone: "positive"},
				{Label: "GitHub CLI", Value: "Signed out", Tone: "warning", Note: "Run gh auth login"},
			}}},
			want: func(v *extensionview.View) {
				v.Facts = &activityview.Facts{Title: "Programs", Rows: []activityview.Fact{
					{Label: "Git", Value: "2.54.0", Tone: "positive"},
					{Label: "GitHub CLI", Value: "Signed out", Tone: "warning", Note: "Run gh auth login"},
				}}
			},
		},
		{name: "a title without rows", desired: "enabled", activity: view.Activity{Facts: notice.Facts{Title: "Programs"}}, want: unchanged},
		{
			name:     "left out by two agents",
			desired:  "enabled",
			activity: view.Activity{LeftOutBy: []tool.Limits{{DisplayName: "Hermes", Servers: 16}, {DisplayName: "Small", Servers: 3}}},
			want: func(v *extensionview.View) {
				v.LeftOutBy = []activityview.AgentLimit{{Agent: "Hermes", Extensions: 15}, {Agent: "Small", Extensions: 2}}
			},
		},
		{
			name:     "a background job that was switched off",
			desired:  "enabled",
			activity: view.Activity{Health: jobOff},
			want: func(v *extensionview.View) {
				v.Stopped = []activityview.StoppedJob{{Name: "fs.changed in /one", Reason: "out of CPU time"}}
			},
		},
		{
			name:     "crashed",
			desired:  "enabled",
			activity: view.Activity{Health: crashed},
			want:     func(v *extensionview.View) { v.State, v.Reason = "crashed", "gave up" },
		},
		{name: "a disabled extension keeps its record", desired: "disabled", activity: view.Activity{Health: crashed}, want: unchanged},
		{name: "a disabled extension runs no jobs", desired: "disabled", activity: view.Activity{Health: jobOff}, want: unchanged},
		{
			name:     "healthy keeps the record",
			desired:  "enabled",
			activity: view.Activity{Health: domainhealth.Health{State: domainhealth.StateHealthy}},
			want:     unchanged,
		},
		{
			name:     "needs a keychain",
			desired:  "disabled",
			activity: view.Activity{Grants: secret},
			want:     func(v *extensionview.View) { v.NeedsKeychain = true },
		},
		{name: "has a keychain", desired: "enabled", activity: view.Activity{Grants: secret, KeychainAvailable: true}, want: unchanged},
		{name: "asks for no secret", desired: "enabled", activity: view.Activity{Grants: other, KeychainAvailable: false}, want: unchanged},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := held(tt.desired)
			want := held(tt.desired)
			tt.want(&want)

			view.Apply(&got, tt.activity)

			assert.Equal(t, want, got)
		})
	}
}
