package xunit

import (
	"encoding/xml"
	"fmt"
	"io"

	"github.com/char2cs/crowbar/api/tests/flows/registry/result"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

const junitIndent = "  "

func WriteJUnit(
	writer io.Writer,
	platform result.Platform,
	outcomes []verdict.Outcome,
) error {
	suite := junitSuite{Name: string(platform), Tests: len(outcomes)}
	for _, outcome := range outcomes {
		suite.Cases = append(suite.Cases, caseOf(outcome))
	}
	for _, testCase := range suite.Cases {
		if testCase.Failure != nil {
			suite.Failures++
		}
		if testCase.Skipped != nil {
			suite.Skipped++
		}
	}
	encoded, err := xml.MarshalIndent(junitDocument{Suites: []junitSuite{suite}}, "", junitIndent)
	if err != nil {
		return fmt.Errorf("write junit: encode: %w", err)
	}
	if _, err = io.WriteString(writer, xml.Header+string(encoded)+"\n"); err != nil {
		return fmt.Errorf("write junit: %w", err)
	}
	return nil
}

func caseOf(
	outcome verdict.Outcome,
) (
	testCase junitCase,
) {
	testCase = junitCase{ClassName: string(outcome.Job.Case.ID), Name: outcome.Job.Case.Name()}
	switch outcome.Status {
	case verdict.StatusFailed:
		testCase.Failure = &junitMessage{Message: outcome.Err.Error()}
	case verdict.StatusSkipped:
		testCase.Skipped = &junitMessage{Message: outcome.Err.Error()}
	case verdict.StatusPassed:
	}
	return testCase
}
