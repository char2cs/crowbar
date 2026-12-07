package command

const (
	maxIgnorePatterns   = 1000
	maxIgnorePatternLen = 1 << 10
	maxIgnoreListBytes  = 64 << 10
)

func checkIgnoreLimits(
	patterns []string,
) error {
	if len(patterns) > maxIgnorePatterns {
		return ErrIgnoreTooManyList
	}
	total := 0
	for _, pattern := range patterns {
		if len(pattern) > maxIgnorePatternLen {
			return ErrIgnoreTooLong
		}
		total += len(pattern)
	}
	if total > maxIgnoreListBytes {
		return ErrIgnoreTooLarge
	}
	return nil
}
