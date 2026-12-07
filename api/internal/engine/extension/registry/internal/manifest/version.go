package manifest

import (
	"cmp"
	"strconv"
	"strings"
)

const (
	versionParts     = 3
	versionSeparator = "."
)

type version struct {
	major int
	minor int
	patch int
}

func parseVersion(text string) (
	parsed version,
	ok bool,
) {
	parts := strings.Split(text, versionSeparator)
	if len(parts) != versionParts {
		return version{}, false
	}
	numbers := make([]int, 0, versionParts)
	for _, part := range parts {
		number, numeric := parseNumber(part)
		if !numeric {
			return version{}, false
		}
		numbers = append(numbers, number)
	}
	return version{major: numbers[0], minor: numbers[1], patch: numbers[2]}, true
}

func parseNumber(text string) (
	number int,
	ok bool,
) {
	if !isDigits(text) {
		return 0, false
	}
	number, err := strconv.Atoi(text)
	return number, err == nil
}

func compareVersions(
	left version,
	right version,
) int {
	return cmp.Or(
		cmp.Compare(left.major, right.major),
		cmp.Compare(left.minor, right.minor),
		cmp.Compare(left.patch, right.patch),
	)
}
