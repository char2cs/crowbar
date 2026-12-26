package coverage

import (
	"errors"
	"fmt"
	"slices"
)

var ErrUncovered = errors.New("extkit: not exercised by any sample")

func Coverage(
	witDir string,
	samples []string,
) (
	err error,
) {
	loaded, err := loadSamples(samples)
	if err != nil {
		return fmt.Errorf("coverage: %w", err)
	}
	functions, err := importedFunctions(witDir)
	if err != nil {
		return fmt.Errorf("coverage: %w", err)
	}
	for _, surface := range surfaces() {
		if !slices.ContainsFunc(loaded, surface.exercised) {
			err = errors.Join(err, fmt.Errorf("surface %s: %w", surface.name, ErrUncovered))
		}
	}
	for _, function := range functions {
		if !slices.ContainsFunc(loaded, function.exercisedBy) {
			err = errors.Join(err, fmt.Errorf("import %s: %w", function, ErrUncovered))
		}
	}
	return err
}
