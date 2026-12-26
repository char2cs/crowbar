package junit

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

var (
	ErrNoCases        = errors.New("registry: the report holds no test case")
	ErrSkippedCase    = errors.New("registry: a selected case was skipped")
	ErrMissingJourney = errors.New("registry: a journey ran no case on the surface")
)

func RequireRan(
	reader io.Reader,
	surface kind.Surface,
	journeys []kind.ID,
) error {
	cases, err := reportedCases(reader)
	if err != nil {
		return fmt.Errorf("require ran: %w", err)
	}
	if len(cases) == 0 {
		return fmt.Errorf("require ran: %w", ErrNoCases)
	}
	problems := make([]error, 0, len(journeys))
	for _, testCase := range cases {
		if testCase.Skipped != nil {
			problems = append(problems, fmt.Errorf("%s %s: %w", testCase.ClassName, testCase.Name, ErrSkippedCase))
		}
	}
	for _, journey := range journeys {
		ran := slices.ContainsFunc(cases, func(testCase junitCase) bool {
			return testCase.ClassName == string(journey) && strings.HasPrefix(testCase.Name, string(surface)+"/")
		})
		if !ran {
			problems = append(problems, fmt.Errorf("%s on %s: %w", journey, surface, ErrMissingJourney))
		}
	}
	return errors.Join(problems...)
}

func reportedCases(
	reader io.Reader,
) (
	cases []junitCase,
	err error,
) {
	var document junitDocument
	if err = xml.NewDecoder(reader).Decode(&document); errors.Is(err, io.EOF) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("decode report: %w", err)
	}
	cases = document.Cases
	for _, suite := range document.Suites {
		cases = append(cases, suite.Cases...)
	}
	return cases, nil
}
