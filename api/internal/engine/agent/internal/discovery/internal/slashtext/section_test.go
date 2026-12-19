package slashtext_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/capture"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type textSectionFailure struct {
	name    string
	exec    *scriptedExecutor
	pattern string
	want    error
	wantMsg string
}

func runTextSectionFailure(
	t *testing.T,
	tc textSectionFailure,
) {
	t.Helper()
	spec := textSectionSpec()
	if tc.pattern != "" {
		spec.Pipeline.ItemPattern = tc.pattern
	}
	_, err := slashProbe(t, descriptorWith(spec), tc.exec)

	require.Error(t, err)
	assertFailure(t, err, tc.want, tc.wantMsg)
}

func assertFailure(
	t *testing.T,
	err error,
	want error,
	wantMsg string,
) {
	t.Helper()
	if want != nil {
		require.ErrorIs(t, err, want)
	}
	if wantMsg != "" {
		assert.ErrorContains(t, err, wantMsg)
	}
}

func TestSlashTextSection_Probe_FailsOnUnusableOutput(t *testing.T) {
	tests := []textSectionFailure{
		{
			name: "non-JSON output is malformed",
			exec: &scriptedExecutor{replies: map[string]string{"debug prompt-input": "not json"}},
			want: capture.ErrCatalogMalformedOutput,
		},
		{
			name: "output without a marked block is malformed",
			exec: &scriptedExecutor{replies: map[string]string{"debug prompt-input": `[]`}},
			want: capture.ErrCatalogMalformedOutput,
		},
		{
			name:    "an invalid item pattern is reported",
			exec:    textSectionReply(t, "- a: one"),
			pattern: "(",
			wantMsg: "item_pattern",
		},
		{
			name:    "a failed command is propagated",
			exec:    &scriptedExecutor{errs: map[string]error{"debug prompt-input": errors.New("boom")}},
			wantMsg: "boom",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			runTextSectionFailure(t, tc)
		})
	}
}
