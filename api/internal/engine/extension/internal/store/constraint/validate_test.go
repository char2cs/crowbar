package constraint_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
)

func TestSetValidatesRules(t *testing.T) {
	tests := []struct {
		name    string
		rule    constraint.Rule
		wantErr error
	}{
		{name: "file-write deny", rule: lockDeny()},
		{name: "move deny", rule: constraint.Rule{On: constraint.Move, Effect: constraint.Deny, Reason: "pinned"}},
		{name: "move run", rule: reparent()},
		{name: "unknown op", rule: constraint.Rule{On: "delete", Effect: constraint.Deny, Reason: "r"}, wantErr: model.ErrInvalid},
		{name: "unknown effect", rule: constraint.Rule{On: constraint.Move, Effect: "warn", Reason: "r"}, wantErr: model.ErrInvalid},
		{name: "deny without reason", rule: constraint.Rule{On: constraint.Move, Effect: constraint.Deny}, wantErr: model.ErrInvalid},
		{name: "deny with then", rule: constraint.Rule{On: constraint.Move, Effect: constraint.Deny, Reason: "r", Then: "a"}, wantErr: model.ErrInvalid},
		{name: "run on file-write", rule: constraint.Rule{On: constraint.FileWrite, Effect: constraint.Run, Then: "a"}, wantErr: model.ErrInvalid},
		{name: "run without then", rule: constraint.Rule{On: constraint.Move, Effect: constraint.Run}, wantErr: model.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := constraint.New(newMemoryRecords())

			err := store.Set(context.Background(), "git", "f1", []constraint.Rule{tt.rule})

			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}
