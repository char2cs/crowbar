package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
)

func TestParseChecksGiven(t *testing.T) {
	const tail = "when:\n  - get: {action: a}\nthen:\n  - get: {action: b}\n"
	tests := []struct {
		name    string
		given   string
		wantErr error
	}{
		{name: "several spaces and repos", given: "given:\n  - space: a\n  - space: b\n  - repo: {name: r1, commits: 1}\n  - repo: {name: r2}\n"},
		{name: "engine and hosts", given: "given:\n  - engine: {listen: [unix, tls]}\n  - hosts: [{name: h1, tls: true}, {name: h2}]\n"},
		{name: "a space twice", given: "given:\n  - space: a\n  - space: a\n", wantErr: scenario.ErrDuplicateName},
		{name: "a repo name twice", given: "given:\n  - repo: {name: r}\n  - repo: {name: r}\n", wantErr: scenario.ErrDuplicateName},
		{name: "a host twice", given: "given:\n  - hosts: [{name: h}, {name: h}]\n", wantErr: scenario.ErrDuplicateName},
		{name: "two engines", given: "given:\n  - engine: {listen: [unix]}\n  - engine: {listen: [tls]}\n", wantErr: scenario.ErrSecondEngine},
		{name: "unnamed repos", given: "given:\n  - repo: {commits: 1}\n  - repo: {name: r}\n", wantErr: scenario.ErrUnnamedRepo},
		{name: "a lone unnamed repo", given: "given:\n  - repo: {commits: 1}\n"},
		{name: "no hosts", given: "given:\n  - hosts: []\n", wantErr: arrange.ErrNoHosts},
		{name: "no listeners", given: "given:\n  - engine: {listen: []}\n", wantErr: arrange.ErrNoListener},
		{name: "an unknown listener", given: "given:\n  - engine: {listen: [carrier-pigeon]}\n", wantErr: condition.ErrUnknownListener},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := scenario.Parse([]byte("id: UF-ONB-01\nsurfaces: [api]\n" + tc.given + tail))
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}
