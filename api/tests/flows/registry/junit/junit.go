package junit

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/registry/result"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

var ErrBadCaseName = errors.New("registry: test case name must be <surface>/<variant>")

func ParseJUnit(reader io.Reader) (
	results []result.Result,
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
	results []result.Result,
	err error,
) {
	platform := result.Platform(s.Name)
	if err = platform.Validate(); err != nil {
		return nil, fmt.Errorf("parse junit suite: %w", err)
	}
	for _, testCase := range s.Cases {
		surface, variant, found := strings.Cut(testCase.Name, "/")
		blank := surface == "" || variant == ""
		if !found || blank {
			return nil, fmt.Errorf("parse junit case: %q: %w", testCase.Name, ErrBadCaseName)
		}
		results = append(results, result.Result{
			ID:       kind.ID(testCase.ClassName),
			Platform: platform,
			Surface:  kind.Surface(surface),
			Variant:  condition.Variant(variant),
			Passed:   caseSucceeded(testCase),
		})
	}
	return results, nil
}

func caseSucceeded(testCase junitCase) bool {
	broken := testCase.Failure != nil || testCase.Error != nil
	return !broken && testCase.Skipped == nil
}
