package command

import (
	"path/filepath"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
)

const (
	generationSeparator = "."
	firstGeneration     = 1
)

func nextGeneration(
	aggregate ledger.Aggregate,
	base string,
) uint64 {
	latest := uint64(firstGeneration - 1)
	prefix := strings.ToLower(base + generationSeparator)
	for _, record := range aggregate.Allocations {
		suffix, found := strings.CutPrefix(strings.ToLower(record.Path), prefix)
		if !found {
			continue
		}
		generation, err := strconv.ParseUint(suffix, 10, 64)
		if err == nil {
			latest = max(latest, generation)
		}
	}
	return latest + 1
}

func hintBase(
	directory string,
	hint string,
) (
	base string,
	err error,
) {
	if !filepath.IsLocal(hint) || filepath.Clean(hint) == "." {
		return "", ErrHintInvalid
	}
	return filepath.Join(directory, hint), nil
}
