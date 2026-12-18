package journal_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/journal"
)

func TestLogRecordsOperationsInOrderAndReturnsConfiguredFailure(t *testing.T) {
	errFail := errors.New("fail")
	tests := []struct {
		name    string
		failOn  map[string]error
		ops     []string
		wantErr []error
	}{
		{"no failure", nil, []string{"a", "b"}, []error{nil, nil}},
		{"failure on the second operation", map[string]error{"b": errFail}, []string{"a", "b"}, []error{nil, errFail}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			log := journal.Log{FailOn: tc.failOn}
			for index, op := range tc.ops {
				require.ErrorIs(t, log.Record(op), tc.wantErr[index])
			}
			require.Equal(t, tc.ops, log.Ops())
		})
	}
}

func TestLogOpsReturnsACopy(t *testing.T) {
	log := journal.Log{}
	require.NoError(t, log.Record("a"))
	ops := log.Ops()
	ops[0] = "changed"
	require.Equal(t, []string{"a"}, log.Ops())
}
