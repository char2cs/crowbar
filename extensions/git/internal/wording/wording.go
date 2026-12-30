package wording

import (
	"cmp"
	"strings"
)

const (
	timedOut    = "Git took too long to answer."
	unexplained = "Git could not finish this. Crowbar's log says why."
)

func Sentence(output string) string {
	for line := range strings.SplitSeq(output, "\n") {
		if said, found := prefixed(strings.TrimSpace(line)); found {
			return said
		}
	}
	first, _, _ := strings.Cut(strings.TrimSpace(output), "\n")
	return cmp.Or(first, unexplained)
}

func prefixed(line string) (
	said string,
	found bool,
) {
	said, found = strings.CutPrefix(line, "fatal: ")
	if found {
		return said, true
	}
	return strings.CutPrefix(line, "error: ")
}
