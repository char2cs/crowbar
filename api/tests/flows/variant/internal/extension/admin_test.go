package extension_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/extension"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/journal"
)

func TestAdminRecordsEachOperationAndReturnsConfiguredFailure(t *testing.T) {
	errFail := errors.New("fail")
	ctx := context.Background()
	tests := []struct {
		op   string
		call func(*extension.Admin) error
	}{
		{"disable:sample", func(a *extension.Admin) error { return a.Disable(ctx, "sample") }},
		{"enable:sample", func(a *extension.Admin) error { return a.Enable(ctx, "sample") }},
		{"approve:sample", func(a *extension.Admin) error { return a.Approve(ctx, "sample") }},
		{"crash:sample", func(a *extension.Admin) error { return a.Crash(ctx, "sample") }},
		{"uninstall:sample", func(a *extension.Admin) error { return a.Uninstall(ctx, "sample") }},
		{"install:sample", func(a *extension.Admin) error { return a.Install(ctx, "sample") }},
	}
	for _, tc := range tests {
		t.Run(tc.op, func(t *testing.T) {
			log := &journal.Log{FailOn: map[string]error{tc.op: errFail}}
			admin := &extension.Admin{Log: log}
			require.ErrorIs(t, tc.call(admin), errFail)
			require.Equal(t, []string{tc.op}, log.Ops())
		})
	}
}
