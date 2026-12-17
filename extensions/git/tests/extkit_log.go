//go:build package

package extension

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

const (
	envExtkitLog     = "GIT_EXTKIT_LOG"
	passPrefix       = "--- PASS: TestPackage/"
	skipPrefix       = "--- SKIP: TestPackage/"
	stepSuffix       = " ("
	skippedMarker    = "skipped: "
	skippedSeparator = "; "
	stepOffOn        = "OffOn"
	stepKillWrite    = "KillWrite"
	rerunPrefix      = "Rerun/"
)

var errNoExtkitLog = errors.New(envExtkitLog + " must name the extkit verbose output")

type extkitLog struct {
	passed        []string
	skipped       []string
	notApplicable []string
}

func bundledExemptSteps() []string {
	return []string{stepOffOn, stepKillWrite}
}

func shellOnly(
	id string,
) bool {
	return id == "git.import" || id == "git.import-branches"
}

func stepAfter(
	line string,
	prefix string,
) (
	step string,
	found bool,
) {
	rest, found := strings.CutPrefix(line, prefix)
	if !found {
		return "", false
	}
	step, _, _ = strings.Cut(rest, stepSuffix)
	return step, true
}

func reportedSteps(
	line string,
) (
	steps []string,
) {
	_, rest, found := strings.Cut(line, skippedMarker)
	if !found {
		return nil
	}
	for entry := range strings.SplitSeq(rest, skippedSeparator) {
		step, _, _ := strings.Cut(entry, stepSuffix)
		steps = append(steps, step)
	}
	return steps
}

func parseExtkitLog(
	reader io.Reader,
) (
	parsed extkitLog,
	err error,
) {
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if step, ok := stepAfter(line, passPrefix); ok {
			parsed.passed = append(parsed.passed, step)
		}
		if step, ok := stepAfter(line, skipPrefix); ok {
			parsed.skipped = append(parsed.skipped, step)
		}
		parsed.notApplicable = append(parsed.notApplicable, reportedSteps(line)...)
	}
	return parsed, scanner.Err()
}

func readExtkitLog() (
	parsed extkitLog,
	err error,
) {
	path := os.Getenv(envExtkitLog)
	if path == "" {
		return extkitLog{}, errNoExtkitLog
	}
	handle, err := os.Open(path)
	if err != nil {
		return extkitLog{}, fmt.Errorf("read extkit log: %w", err)
	}
	parsed, err = parseExtkitLog(handle)
	return parsed, errors.Join(err, handle.Close())
}

func (parsed extkitLog) exempt(
	step string,
) bool {
	reported := slices.Contains(parsed.skipped, step) && slices.Contains(parsed.notApplicable, step)
	return reported && slices.Contains(bundledExemptSteps(), step)
}

func (parsed extkitLog) ran(
	step string,
) bool {
	return slices.Contains(parsed.passed, step) || parsed.exempt(step)
}

func (parsed extkitLog) missing(
	actions []string,
) (
	steps []string,
) {
	required := bundledExemptSteps()
	for _, action := range actions {
		if !shellOnly(action) {
			required = append(required, rerunPrefix+action)
		}
	}
	for _, step := range required {
		if !parsed.ran(step) {
			steps = append(steps, step)
		}
	}
	return steps
}
