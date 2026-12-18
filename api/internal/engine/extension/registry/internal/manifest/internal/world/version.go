package world

import (
	"cmp"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/charset"
)

const (
	versionParts     = 3
	versionSeparator = "."
)

type Version struct {
	major int
	minor int
	patch int
}

func ParseVersion(text string) (
	parsed Version,
	ok bool,
) {
	parts := strings.Split(text, versionSeparator)
	if len(parts) != versionParts {
		return Version{}, false
	}
	numbers := make([]int, 0, versionParts)
	for _, part := range parts {
		number, numeric := parseNumber(part)
		if !numeric {
			return Version{}, false
		}
		numbers = append(numbers, number)
	}
	return Version{major: numbers[0], minor: numbers[1], patch: numbers[2]}, true
}

func parseNumber(text string) (
	number int,
	ok bool,
) {
	if !charset.IsDigits(text) {
		return 0, false
	}
	number, err := strconv.Atoi(text)
	return number, err == nil
}

func Compare(
	left Version,
	right Version,
) int {
	return cmp.Or(
		cmp.Compare(left.major, right.major),
		cmp.Compare(left.minor, right.minor),
		cmp.Compare(left.patch, right.patch),
	)
}
