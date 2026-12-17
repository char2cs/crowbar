//go:build package

package acceptance

import (
	"bufio"
	"os"
	"slices"
	"strings"
	"testing"
)

const (
	envExtkitLog = "GIT_EXTKIT_LOG"
	passPrefix   = "--- PASS: TestPackage/"
	passSuffix   = " ("
)

func shellOnly(
	id string,
) bool {
	return id == "git.import" || id == "git.import-branches"
}

func passedStep(line string) (
	step string,
	passed bool,
) {
	rest, found := strings.CutPrefix(line, passPrefix)
	if !found {
		return "", false
	}
	step, _, _ = strings.Cut(rest, passSuffix)
	return step, true
}

func passedSteps(
	t *testing.T,
	path string,
) (passed []string) {
	t.Helper()
	handle, err := os.Open(path)
	must(t, err)
	defer func() { must(t, handle.Close()) }()
	scanner := bufio.NewScanner(handle)
	for scanner.Scan() {
		if step, ok := passedStep(strings.TrimSpace(scanner.Text())); ok {
			passed = append(passed, step)
		}
	}
	must(t, scanner.Err())
	return passed
}

func TestExtkitRanEveryCheckForEveryAction(t *testing.T) {
	archive, _ := openPackage(t)
	manifest, _ := packedEntries(t, archive)
	log := os.Getenv(envExtkitLog)
	if log == "" {
		t.Fatalf("%s must name the extkit verbose output", envExtkitLog)
	}
	passed := passedSteps(t, log)
	if len(manifest.Contributes.Actions) == 0 {
		t.Fatal("manifest declares no actions")
	}
	for _, step := range []string{"OffOn", "KillWrite"} {
		if !slices.Contains(passed, step) {
			t.Errorf("%s ran zero cases", step)
		}
	}
	for _, action := range manifest.Contributes.Actions {
		if shellOnly(action.ID) {
			continue
		}
		t.Run(action.ID, func(t *testing.T) {
			requirePassed(t, passed, "Rerun/"+action.ID)
		})
	}
}

func requirePassed(
	t *testing.T,
	passed []string,
	step string,
) {
	t.Helper()
	if !slices.Contains(passed, step) {
		t.Fatal("same-key re-run ran zero cases")
	}
}
