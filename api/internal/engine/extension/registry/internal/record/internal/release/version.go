package release

import (
	"cmp"
	"strconv"
	"strings"
)

const (
	versionParts     = 3
	versionSeparator = "."
)

type Version string

func (v Version) String() string { return string(v) }

func (v Version) Compare(
	other Version,
) int {
	left := v.numbers()
	right := other.numbers()
	for i := range versionParts {
		if order := cmp.Compare(left[i], right[i]); order != 0 {
			return order
		}
	}
	return 0
}

func (v Version) numbers() (
	numbers [versionParts]int,
) {
	parts := strings.Split(string(v), versionSeparator)
	if len(parts) != versionParts {
		return numbers
	}
	for i, part := range parts {
		number, err := strconv.Atoi(part)
		if err != nil {
			return [versionParts]int{}
		}
		numbers[i] = number
	}
	return numbers
}
