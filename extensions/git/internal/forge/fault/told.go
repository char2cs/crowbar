package fault

import (
	"fmt"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/extensions/guest/problem"
)

const (
	signedOutSentence = "%[2]s isn't signed in to %[1]s. Run `%[2]s auth login` in a terminal."
	deniedSentence    = "%[1]s gives your sign-in no access to this. Check the repository and what your account may do there."
	offlineSentence   = "%[1]s can't be reached. Check the network."
	limitedSentence   = "%[1]s's rate limit is reached. Try again later."
)

func tellings() []telling {
	return []telling{
		{problem.KindUnavailable, limitedSentence, []string{"rate limit"}},
		{problem.KindUnavailable, signedOutSentence, []string{
			"auth login", "not logged in", "http 401", "401 unauthorized", "authentication failed", "could not read username",
		}},
		{problem.KindRefused, deniedSentence, []string{
			"http 403", "403 forbidden", "http 404", "404 not found", "permission denied", "requested url returned error: 403", "repository not found",
		}},
		{problem.KindUnavailable, offlineSentence, []string{
			"error connecting to", "dial tcp", "no such host", "could not resolve host", "connection refused", "failed to connect",
			"connection timed out", "i/o timeout", "network is unreachable",
		}},
	}
}

func signed(
	said string,
	signs []string,
) bool {
	return slices.ContainsFunc(signs, func(sign string) bool { return strings.Contains(said, sign) })
}

func Told(
	site Site,
	stderr string,
) (
	told problem.Error,
	found bool,
) {
	said := strings.ToLower(stderr)
	for _, known := range tellings() {
		if signed(said, known.signs) {
			return problem.Error{Kind: known.kind, Message: fmt.Sprintf(known.sentence, site.Name, site.Tool)}, true
		}
	}
	return problem.Error{}, false
}
