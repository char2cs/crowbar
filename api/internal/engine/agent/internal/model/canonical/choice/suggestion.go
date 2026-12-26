package choice

import (
	"strconv"
	"strings"
)

const suggestionPrefix = "suggestion-"

func SuggestionOptionID(i int) string {
	return suggestionPrefix + strconv.Itoa(i)
}

func SuggestionIndex(optionID string) (
	int,
	bool,
) {
	n, ok := strings.CutPrefix(optionID, suggestionPrefix)
	if !ok {
		return 0, false
	}
	i, err := strconv.Atoi(n)
	if err != nil {
		return 0, false
	}
	return i, i >= 0
}
