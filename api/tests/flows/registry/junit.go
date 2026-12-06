package registry

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

var ErrBadCaseName = errors.New("registry: test case name must be <surface>/<variant>")

func ParseJUnit(reader io.Reader) (
	results []Result,
	err error,
) {
	var document junitDocument
	if err = xml.NewDecoder(reader).Decode(&document); err != nil {
		return nil, fmt.Errorf("parse junit: %w", err)
	}
	suites := document.Suites
	if len(document.Cases) > 0 {
		suites = append(suites, junitSuite{Name: document.Name, Cases: document.Cases})
	}
	for _, suite := range suites {
		suiteResults, suiteErr := suiteResults(suite)
		if suiteErr != nil {
			return nil, suiteErr
		}
		results = append(results, suiteResults...)
	}
	return results, nil
}

func suiteResults(
	s junitSuite,
) (
	results []Result,
	err error,
) {
	platform := Platform(s.Name)
	if err = platform.Validate(); err != nil {
		return nil, fmt.Errorf("parse junit suite: %w", err)
	}
	for _, testCase := range s.Cases {
		surface, variant, found := strings.Cut(testCase.Name, "/")
		blank := surface == "" || variant == ""
		if !found || blank {
			return nil, fmt.Errorf("parse junit case: %q: %w", testCase.Name, ErrBadCaseName)
		}
		results = append(results, Result{
			ID:       scenario.ID(testCase.ClassName),
			Platform: platform,
			Surface:  scenario.Surface(surface),
			Variant:  scenario.Variant(variant),
			Passed:   caseSucceeded(testCase),
		})
	}
	return results, nil
}

func caseSucceeded(testCase junitCase) bool {
	broken := testCase.Failure != nil || testCase.Error != nil
	return !broken && testCase.Skipped == nil
}
