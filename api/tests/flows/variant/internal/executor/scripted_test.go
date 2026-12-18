package executor_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/executor"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

func TestScriptedReturnsTheResultOfTheCaseAndCountsCalls(t *testing.T) {
	errCase := errors.New("case failed")
	tests := []struct {
		name    string
		results map[string]error
		wantErr error
	}{
		{"unscripted case passes", nil, nil},
		{"scripted failure is returned", map[string]error{"UF-THR-03": errCase}, errCase},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			scripted := &executor.Scripted{Results: tc.results}
			job := verdict.Job{Case: verdict.Case{ID: "UF-THR-03"}}
			require.ErrorIs(t, scripted.Execute(context.Background(), job), tc.wantErr)
			require.EqualValues(t, 1, scripted.Calls.Load())
		})
	}
}
