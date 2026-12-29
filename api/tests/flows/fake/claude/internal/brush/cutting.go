package brush

import (
	"math/rand/v2"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/char2cs/crowbar/api/tests/flows/fake"
)

func cutUp(
	frame string,
	number uint64,
	by *fake.Pieces,
) (pieces []string) {
	if by == nil {
		return []string{frame}
	}
	places := rand.New(rand.NewPCG(by.Seed, number)).Perm(len(frame) - 1)
	places = places[:min(by.Cuts, len(places))]
	slices.Sort(places)
	from := 0
	for _, place := range places {
		pieces = append(pieces, frame[from:place+1])
		from = place + 1
	}
	return append(pieces, frame[from:])
}

func complete(
	piece string,
) bool {
	last, _ := utf8.DecodeLastRuneInString(piece)
	return last != utf8.RuneError && !endsInSequence(piece)
}

func endsInSequence(
	piece string,
) bool {
	at := strings.LastIndex(piece, "\x1b")
	if at < 0 {
		return false
	}
	sequence := piece[at+1:]
	parameters, control := strings.CutPrefix(sequence, "[")
	ended := strings.ContainsFunc(parameters, func(r rune) bool { return r >= '@' })
	return sequence == "" || (control && !ended)
}
