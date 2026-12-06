package quoted

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	quoteChars = "\"'`"
	escapeChar = '\\'
	identPunct = "_-$"
	notFound   = -1
)

func After(
	line string,
	keys ...string,
) []string {
	return Continued("", line, keys...)
}

func Continued(
	lead string,
	line string,
	keys ...string,
) []string {
	return scan(lead, line, func(before string) bool {
		return endsWithKey(before, keys)
	})
}

func All(line string) []string {
	return scan("", line, func(string) bool {
		return true
	})
}

func scan(
	lead string,
	line string,
	wanted func(before string) bool,
) (values []string) {
	for start := 0; start < len(line); {
		if !strings.ContainsRune(quoteChars, rune(line[start])) {
			start++
			continue
		}
		end := closing(line, start)
		if end == notFound {
			return values
		}
		if wanted(contextBefore(lead, line[:start])) {
			values = append(values, line[start+1:end])
		}
		start = end + 1
	}
	return values
}

func contextBefore(
	lead string,
	before string,
) string {
	if strings.TrimSpace(before) == "" {
		return lead + " " + before
	}
	return before
}

func closing(
	line string,
	start int,
) int {
	for index := start + 1; index < len(line); index++ {
		if line[index] == escapeChar {
			index++
			continue
		}
		if line[index] == line[start] {
			return index
		}
	}
	return notFound
}

func endsWithKey(
	before string,
	keys []string,
) bool {
	spaced := strings.Join(strings.Fields(before), " ")
	compact := tightener().Replace(spaced)
	return slices.ContainsFunc(keys, func(key string) bool {
		head, found := strings.CutSuffix(compact, key)
		return found && !endsInIdentifier(head)
	})
}

func tightener() *strings.Replacer {
	return strings.NewReplacer(" =", "=", "= ", "=", " (", "(", "( ", "(")
}

func endsInIdentifier(text string) bool {
	if text == "" {
		return false
	}
	last, _ := utf8.DecodeLastRuneInString(text)
	return unicode.IsLetter(last) || unicode.IsDigit(last) || strings.ContainsRune(identPunct, last)
}
