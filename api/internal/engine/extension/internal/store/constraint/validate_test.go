package constraint_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint/constrainttest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint/ruleset"
)

func TestSetValidatesRules(t *testing.T) {
	tests := []struct {
		name    string
		rule    ruleset.Rule
		wantErr error
	}{
		{name: "file-write deny", rule: constrainttest.LockDeny()},
		{name: "move deny", rule: ruleset.Rule{On: ruleset.Move, Effect: ruleset.Deny, Reason: "pinned"}},
		{name: "move run", rule: reparent()},
		{name: "unknown op", rule: ruleset.Rule{On: "delete", Effect: ruleset.Deny, Reason: "r"}, wantErr: fault.ErrInvalid},
		{name: "unknown effect", rule: ruleset.Rule{On: ruleset.Move, Effect: "warn", Reason: "r"}, wantErr: fault.ErrInvalid},
		{name: "deny without reason", rule: ruleset.Rule{On: ruleset.Move, Effect: ruleset.Deny}, wantErr: fault.ErrInvalid},
		{name: "deny with then", rule: ruleset.Rule{On: ruleset.Move, Effect: ruleset.Deny, Reason: "r", Then: "a"}, wantErr: fault.ErrInvalid},
		{name: "run on file-write", rule: ruleset.Rule{On: ruleset.FileWrite, Effect: ruleset.Run, Then: "a"}, wantErr: fault.ErrInvalid},
		{name: "run without then", rule: ruleset.Rule{On: ruleset.Move, Effect: ruleset.Run}, wantErr: fault.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := constraint.New(newMemoryRecords())

			err := store.Set(context.Background(), "git", "f1", []ruleset.Rule{tt.rule})

			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}
