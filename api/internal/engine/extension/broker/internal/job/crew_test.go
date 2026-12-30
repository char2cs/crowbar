package job_test

import (
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/work"
)

const value = "hunter2-very-secret"

func TestCrew_PutsASecretInAndHidesIt(t *testing.T) {
	f := ready(t)
	order := f.script("k", `printf '%s\n' "$TOKEN"; printf '%s' "$TOKEN" | base64 >&2`)
	order.Program.Secrets = []work.Secret{{Target: "TOKEN", Item: "token"}}

	got := f.run(t, order)

	require.Equal(t, work.Done, got.Outcome, got.Reason)
	assert.Equal(t, "***\n", f.kept(t, work.Output))
	assert.NotContains(t, f.kept(t, work.Log), base64.StdEncoding.EncodeToString([]byte(value))[:12])
	assert.Contains(t, f.kept(t, work.Log), "***")
}

func TestCrew_HidesASecretInTheReason(t *testing.T) {
	f := ready(t)
	order := f.script("k", "true")
	order.Program.Name = "no-such-program-" + value
	order.Program.Secrets = []work.Secret{{Target: "TOKEN", Item: "token"}}

	got := f.run(t, order)

	assert.Equal(t, work.Failed, got.Outcome)
	assert.NotContains(t, got.Reason, value)
	assert.Contains(t, got.Reason, "***")
}

func TestCrew_RefusesASecretItCannotPlace(t *testing.T) {
	tests := []struct {
		name   string
		secret work.Secret
		says   string
	}{
		{"an item the keychain does not have", work.Secret{Target: "TOKEN", Item: "absent"}, "the keychain has no item named absent"},
		{"a variable without a name", work.Secret{Target: "", Item: "token"}, "can't name a variable"},
		{"a variable with a value in its name", work.Secret{Target: "A=B", Item: "token"}, "can't name a variable"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := ready(t)
			order := f.script("k", "echo ran")
			order.Program.Secrets = []work.Secret{tt.secret}

			got := f.run(t, order)

			assert.Equal(t, work.Failed, got.Outcome)
			assert.Contains(t, got.Reason, tt.says)
			assert.Empty(t, f.kept(t, work.Output))
		})
	}
}

func TestCrew_WhatIsHeldBackAndDoesNotFitSpoilsADoneJob(t *testing.T) {
	f := ready(t)
	order := f.script("k", `head -c 60 /dev/zero; printf 'hunter2-'`)
	order.Program.Secrets = []work.Secret{{Target: "TOKEN", Item: "token"}}

	got := f.run(t, order)

	assert.Equal(t, work.Failed, got.Outcome)
	assert.Contains(t, got.Reason, "more than the 32 MiB")
}
