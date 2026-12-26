package catalog

import (
	"strings"
)

func isDigit(
	r rune,
) bool {
	return r >= '0' && r <= '9'
}

func isLowerLetter(
	r rune,
) bool {
	return r >= 'a' && r <= 'z'
}

func isStepNameRest(
	r rune,
) bool {
	return isLowerLetter(r) || isDigit(r) || r == '-'
}

func validStepName(
	name string,
) bool {
	notRest := func(r rune) bool { return !isStepNameRest(r) }
	present := name != ""
	if !present {
		return false
	}
	startsLower := isLowerLetter(rune(name[0]))
	restValid := strings.IndexFunc(name[1:], notRest) < 0
	return startsLower && restValid
}
