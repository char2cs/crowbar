package lint_test

import (
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/lint"
	"github.com/char2cs/crowbar/api/tests/flows/registry"
)

const expectedIDs = `
UF-APR-01
UF-CLI-01 UF-CLI-02 UF-CLI-03 UF-CLI-04
UF-CMP-01 UF-CMP-02 UF-CMP-03 UF-CMP-04 UF-CMP-05 UF-CMP-06 UF-CMP-07 UF-CMP-08 UF-CMP-09
UF-EXT-01 UF-EXT-02 UF-EXT-03 UF-EXT-04 UF-EXT-05 UF-EXT-06 UF-EXT-07 UF-EXT-08 UF-EXT-09
UF-GIT-02 UF-GIT-03 UF-GIT-04 UF-GIT-05 UF-GIT-06 UF-GIT-07 UF-GIT-08 UF-GIT-09 UF-GIT-10
UF-GIT-11 UF-GIT-12 UF-GIT-13 UF-GIT-14 UF-GIT-15 UF-GIT-16 UF-GIT-17 UF-GIT-18 UF-GIT-19
UF-GIT-20 UF-GIT-21 UF-GIT-22 UF-GIT-23 UF-GIT-24 UF-GIT-25 UF-GIT-26
UF-HST-01 UF-HST-02 UF-HST-03 UF-HST-04 UF-HST-05
UF-LIF-01 UF-LIF-02 UF-LIF-03 UF-LIF-04 UF-LIF-05 UF-LIF-06 UF-LIF-07 UF-LIF-08
UF-NTF-01 UF-NTF-02
UF-ONB-01 UF-ONB-02 UF-ONB-03 UF-ONB-04 UF-ONB-05 UF-ONB-06 UF-ONB-07 UF-ONB-08 UF-ONB-09
UF-ONB-10
UF-PRV-01 UF-PRV-02 UF-PRV-03 UF-PRV-04 UF-PRV-05 UF-PRV-06 UF-PRV-07 UF-PRV-08 UF-PRV-09
UF-PRV-10 UF-PRV-11 UF-PRV-12 UF-PRV-13 UF-PRV-14 UF-PRV-15
UF-REV-01 UF-REV-02 UF-REV-03 UF-REV-04 UF-REV-05 UF-REV-06 UF-REV-07 UF-REV-08 UF-REV-09
UF-SET-01 UF-SET-02 UF-SET-03 UF-SET-04 UF-SET-06 UF-SET-07
UF-SPC-01 UF-SPC-02 UF-SPC-03 UF-SPC-04 UF-SPC-05 UF-SPC-06 UF-SPC-07
UF-THR-01 UF-THR-02 UF-THR-03 UF-THR-04 UF-THR-05 UF-THR-06 UF-THR-07 UF-THR-08 UF-THR-09
UF-THR-10 UF-THR-11 UF-THR-12 UF-THR-13 UF-THR-14 UF-THR-15 UF-THR-16 UF-THR-17 UF-THR-18
UF-THR-19 UF-THR-20 UF-THR-21 UF-THR-22 UF-THR-23 UF-THR-24 UF-THR-25 UF-THR-26 UF-THR-27
UF-TOL-01 UF-TOL-02 UF-TOL-03 UF-TOL-04 UF-TOL-05 UF-TOL-06 UF-TOL-07 UF-TOL-08 UF-TOL-09 UF-TOL-10 UF-TOL-11 UF-TOL-12 UF-TOL-21 UF-TOL-22 UF-TOL-23 UF-TOL-24
UF-TRE-01 UF-TRE-02 UF-TRE-03 UF-TRE-04 UF-TRE-05 UF-TRE-06 UF-TRE-07 UF-TRE-08 UF-TRE-09
UF-TRE-10 UF-TRE-11 UF-TRE-12 UF-TRE-13
UF-TRE-14 UF-TRE-15 UF-TRE-16 UF-TRE-17 UF-TRE-18 UF-TRE-19 UF-TRE-20 UF-TRE-21 UF-TRE-22 UF-TRE-23
UF-WIN-01 UF-WIN-02 UF-WIN-03 UF-WIN-04 UF-WIN-05
UF-WRK-01 UF-WRK-02 UF-WRK-03 UF-WRK-04 UF-WRK-05 UF-WRK-06 UF-WRK-07 UF-WRK-08 UF-WRK-09
UF-WRK-10 UF-WRK-11 UF-WRK-12 UF-WRK-13 UF-WRK-14 UF-WRK-15 UF-WRK-16 UF-WRK-17 UF-WRK-18
UF-WRK-19
UF-VER-01 UF-VER-02 UF-VER-03
`

func TestScanRejectsForbiddenSuiteCode(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		wantErr error
	}{
		{
			name:   "clean file",
			source: "package flow\n\nfunc run() {}\n",
		},
		{
			name:    "imports api/internal",
			source:  "package flow\n\nimport _ \"github.com/char2cs/crowbar/api/internal/store\"\n",
			wantErr: lint.ErrInternalImport,
		},
		{
			name:    "imports api/internal root",
			source:  "package flow\n\nimport _ \"github.com/char2cs/crowbar/api/internal\"\n",
			wantErr: lint.ErrInternalImport,
		},
		{
			name:   "import with a similar prefix is allowed",
			source: "package flow\n\nimport _ \"github.com/char2cs/crowbar/api/internals\"\n",
		},
		{
			name:    "calls time.Sleep",
			source:  "package flow\n\nimport \"time\"\n\nfunc run() { time.Sleep(time.Second) }\n",
			wantErr: lint.ErrSleep,
		},
		{
			name:    "references WaitQuiescent",
			source:  "package flow\n\nfunc run(s server) { s.WaitQuiescent() }\n",
			wantErr: lint.ErrWaitQuiescent,
		},
		{
			name:    "contains a comment",
			source:  "package flow\n\n// run does nothing\nfunc run() {}\n",
			wantErr: lint.ErrComment,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			files := fstest.MapFS{"suite/suite.go": {Data: []byte(tc.source)}}
			require.ErrorIs(t, lint.Scan(files), tc.wantErr)
		})
	}
}

func TestSuiteTreeIsClean(t *testing.T) {
	require.NoError(t, lint.Scan(os.DirFS("..")))
}

func TestRegistryIDsMatchUserFlows(t *testing.T) {
	flows, err := registry.Load(os.DirFS(".."), "flows.yaml")
	require.NoError(t, err)
	got := make([]string, 0, len(flows.Flows))
	for _, entry := range flows.Flows {
		got = append(got, string(entry.ID))
	}
	want := strings.Fields(expectedIDs)
	slices.Sort(got)
	slices.Sort(want)
	require.Equal(t, want, got)
}
