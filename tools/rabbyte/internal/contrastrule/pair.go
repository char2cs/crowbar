package contrastrule

import (
	"maps"
	"slices"
	"strings"
)

const (
	syntaxPrefix        = "--syntax-"
	backgroundToken     = "--background"
	destructiveToken    = "--destructive"
	destructiveTextName = "--destructive-foreground"
	destructiveLabel    = "destructive fill"
	lightCanvas         = "#ffffff"
)

type pair struct {
	label      string
	foreground string
	background string
}

func lightPairs(light *scope) []pair {
	pairs := syntaxPairs(light, lightCanvas)
	return append(pairs, pair{label: destructiveLabel, foreground: destructiveToken, background: lightCanvas})
}

func darkPairs(dark *scope) []pair {
	pairs := syntaxPairs(dark, backgroundToken)
	return append(pairs, pair{label: destructiveLabel, foreground: destructiveTextName, background: destructiveToken})
}

func syntaxPairs(
	themeScope *scope,
	background string,
) (pairs []pair) {
	for _, token := range slices.Sorted(maps.Keys(themeScope.names())) {
		if isDedicatedSyntax(token) {
			pairs = append(pairs, pair{label: token, foreground: token, background: background})
		}
	}
	return pairs
}

func isDedicatedSyntax(token string) bool {
	key, found := strings.CutPrefix(token, syntaxPrefix)
	return found && !slices.Contains(boundSyntax(), key)
}

func boundSyntax() []string {
	return []string{
		"comment",
		"variable",
		"punctuation",
		"operator",
		"error",
		"markdown-strikethrough",
		"markdown-quote",
	}
}
