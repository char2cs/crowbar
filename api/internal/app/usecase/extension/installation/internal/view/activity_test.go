package view_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/model/extensionview"
	"github.com/char2cs/crowbar/api/internal/app/usecase/extension/installation/internal/view"
	domainhealth "github.com/char2cs/crowbar/api/internal/domain/extension/health"
	"github.com/char2cs/crowbar/api/internal/domain/extension/notice"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func retryAt() time.Time {
	return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
}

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
	backoff := domainhealth.Health{State: domainhealth.StateBackoff, Reason: "trapped", RetryAt: retryAt()}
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
				v.Status = []extensionview.StatusLine{{Tone: "warn", Text: "slow"}}
			},
		},
		{
			name:     "left out of hermes",
			desired:  "enabled",
			activity: view.Activity{HermesLeftOut: true},
			want:     func(v *extensionview.View) { v.HermesLeftOut = true },
		},
		{
			name:     "backing off",
			desired:  "enabled",
			activity: view.Activity{Health: backoff},
			want: func(v *extensionview.View) {
				v.State, v.Reason, v.RetryAt = "backoff", "trapped", retryAt()
			},
		},
		{
			name:     "crashed",
			desired:  "enabled",
			activity: view.Activity{Health: crashed},
			want:     func(v *extensionview.View) { v.State, v.Reason = "crashed", "gave up" },
		},
		{name: "a disabled extension keeps its record", desired: "disabled", activity: view.Activity{Health: crashed}, want: unchanged},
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
