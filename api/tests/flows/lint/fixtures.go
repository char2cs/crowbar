package lint

import (
	"errors"
	"fmt"
	"io/fs"

	fixture "github.com/char2cs/crowbar/api/tests/flows/fixtures"
)

var ErrMissingFixture = errors.New("scenario names a fixture that does not exist")

func ScanFixtures(
	fixtures fs.FS,
	scenarios fs.FS,
) error {
	missing, err := fixture.Missing(fixtures, scenarios)
	if err != nil {
		return fmt.Errorf("scan fixtures: %w", err)
	}
	failures := make([]error, 0, len(missing))
	for _, name := range missing {
		failures = append(failures, fmt.Errorf("%s: %w", name, ErrMissingFixture))
	}
	return errors.Join(failures...)
}
