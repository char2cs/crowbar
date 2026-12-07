package match

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
)

const (
	wordBoundary        = `\b`
	caseInsensitiveFlag = `(?i)`
	allMatches          = -1
	supplementaryPlane  = 0x10000
	singleUnit          = 1
	surrogatePairUnits  = 2
)

var errEmptyQuery = errors.New("match: build pattern: query must not be empty")

func BuildPattern(
	query string,
	options PatternOptions,
) (
	re *regexp.Regexp,
	err error,
) {
	if query == "" {
		return nil, errEmptyQuery
	}

	pat := query
	if !options.Regex {
		pat = regexp.QuoteMeta(query)
	}
	if options.WholeWord {
		pat = wordBoundary + pat + wordBoundary
	}
	if !options.CaseSensitive {
		pat = caseInsensitiveFlag + pat
	}

	compiled, compileErr := regexp.Compile(pat)
	if compileErr != nil {
		return nil, fmt.Errorf("match: build pattern: %w", compileErr)
	}
	return compiled, nil
}

func FindMatches(
	re *regexp.Regexp,
	lineText string,
) (spans []Span) {
	pairs := re.FindAllStringIndex(lineText, allMatches)
	if len(pairs) == 0 {
		return nil
	}

	runes := []rune(lineText)
	spans = make([]Span, 0, len(pairs))
	for _, pair := range pairs {
		spans = append(spans, Span{
			Start: byteToUTF16Col(runes, pair[0]),
			End:   byteToUTF16Col(runes, pair[1]),
		})
	}
	return spans
}

func IsBinary(
	sample []byte,
) bool {
	return slices.Contains(sample, 0)
}

func byteToUTF16Col(
	runes []rune,
	byteOffset int,
) (col int) {
	consumed := 0
	for _, r := range runes {
		if consumed >= byteOffset {
			break
		}
		consumed += len(string(r))
		col += utf16Units(r)
	}
	return col
}

func utf16Units(r rune) int {
	if r >= supplementaryPlane {
		return surrogatePairUnits
	}
	return singleUnit
}
