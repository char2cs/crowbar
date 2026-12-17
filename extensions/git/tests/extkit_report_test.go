//go:build package

package acceptance

import (
	"bufio"
	"os"
	"strings"
	"testing"
)

const (
	envExtkitLog = "GIT_EXTKIT_LOG"
	passPrefix   = "--- PASS: TestPackage/"
	passSuffix   = " ("
)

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
) (passed map[string]bool) {
	t.Helper()
	handle, err := os.Open(path)
	must(t, err)
	defer func() { must(t, handle.Close()) }()
	passed = map[string]bool{}
	scanner := bufio.NewScanner(handle)
	for scanner.Scan() {
		if step, ok := passedStep(strings.TrimSpace(scanner.Text())); ok {
			passed[step] = true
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
		if !passed[step] {
			t.Errorf("%s ran zero cases", step)
		}
	}
	for _, action := range manifest.Contributes.Actions {
		t.Run(action.ID, func(t *testing.T) {
			requirePassed(t, passed, "Rerun/"+action.ID)
		})
	}
}

func requirePassed(
	t *testing.T,
	passed map[string]bool,
	step string,
) {
	t.Helper()
	if !passed[step] {
		t.Fatal("same-key re-run ran zero cases")
	}
}
