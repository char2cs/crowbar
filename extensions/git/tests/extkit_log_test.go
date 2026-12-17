//go:build package

package tests

import (
	"slices"
	"strings"
	"testing"
)

const bundledSkipLine = "    extkit_test.go:352: skipped: OffOn (bundled git: extkit: step would reinstall a bundled subject); KillWrite (bundled git: extkit: step would reinstall a bundled subject)"

func TestExtkitLogMissing(t *testing.T) {
	cases := []struct {
		name    string
		log     string
		actions []string
		want    []string
	}{
		{
			name: "everything passed",
			log: strings.Join([]string{
				"    --- PASS: TestPackage/OffOn (1.00s)",
				"    --- PASS: TestPackage/Rerun/git.lock (0.10s)",
				"    --- PASS: TestPackage/KillWrite (1.00s)",
			}, "\n"),
			actions: []string{"git.lock"},
		},
		{
			name: "bundled off-on and kill-write reported not applicable",
			log: strings.Join([]string{
				"    --- SKIP: TestPackage/OffOn (0.00s)",
				"    --- PASS: TestPackage/Rerun/git.lock (0.10s)",
				"    --- SKIP: TestPackage/KillWrite (0.00s)",
				bundledSkipLine,
			}, "\n"),
			actions: []string{"git.lock"},
		},
		{
			name: "skip without the report line is not exempt",
			log: strings.Join([]string{
				"    --- SKIP: TestPackage/OffOn (0.00s)",
				"    --- PASS: TestPackage/KillWrite (1.00s)",
			}, "\n"),
			want: []string{"OffOn"},
		},
		{
			name: "a skipped rerun is never exempt",
			log: strings.Join([]string{
				"    --- PASS: TestPackage/OffOn (1.00s)",
				"    --- SKIP: TestPackage/Rerun/git.lock (0.00s)",
				"    --- PASS: TestPackage/KillWrite (1.00s)",
				"    extkit_test.go:352: skipped: Rerun/git.lock (x)",
			}, "\n"),
			actions: []string{"git.lock"},
			want:    []string{"Rerun/git.lock"},
		},
		{
			name: "shell-only actions are not required",
			log: strings.Join([]string{
				"    --- PASS: TestPackage/OffOn (1.00s)",
				"    --- PASS: TestPackage/KillWrite (1.00s)",
			}, "\n"),
			actions: []string{"git.import", "git.import-branches"},
		},
		{
			name:    "empty log misses everything",
			actions: []string{"git.lock"},
			want:    []string{"OffOn", "KillWrite", "Rerun/git.lock"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			parsed, err := parseExtkitLog(strings.NewReader(tc.log))
			must(t, err)
			if got := parsed.missing(tc.actions); !slices.Equal(got, tc.want) {
				t.Fatalf("missing %v, want %v", got, tc.want)
			}
		})
	}
}

func TestExtkitRanEveryCheckForEveryAction(t *testing.T) {
	manifest, _, _ := loadPackage(t)
	if len(manifest.Contributes.Actions) == 0 {
		t.Fatal("manifest declares no actions")
	}
	parsed, err := readExtkitLog()
	must(t, err)
	actions := make([]string, 0, len(manifest.Contributes.Actions))
	for _, action := range manifest.Contributes.Actions {
		actions = append(actions, action.ID)
	}
	for _, step := range parsed.missing(actions) {
		t.Errorf("extkit ran zero passing cases for %s", step)
	}
	for _, step := range bundledExemptSteps() {
		if parsed.exempt(step) {
			t.Logf("%s not applicable to the bundled git extension: it cannot be uninstalled or reinstalled (offon.md)", step)
		}
	}
}
