package review_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

func TestPendingRenderingOfSeveralThreads(t *testing.T) {
	r := newRig(t)
	rangeComment := review.PostInput{
		Comment:    userComment("line one\r\nline two\rline three"),
		FilePath:   "a.go",
		LineNumber: 4,
		StartLine:  2,
		EndLine:    4,
		Side:       review.SideLeft,
	}
	r.post(t, ownerOne, rangeComment)
	general := r.post(t, ownerOne, review.PostInput{Comment: review.Comment{IsAgent: true, Body: "agent note"}})
	r.openWaits(ownerOne, 1)
	_, err := r.service.Reply(ownerOne, general.ID, review.Comment{Body: strings.Repeat("é", 250)})
	requireNoError(t, err)
	want := "2 review threads need your attention. Reply to or resolve each one.\n" +
		"id  file:lines  side  state  messages\n" +
		"id-1  a.go:2-4  left  unresolved  1\n" +
		"    ana: line one\n      line two\n      line three\n" +
		"id  file:lines  side  state  messages\n" +
		"id-3  general comment  -  unresolved  2\n" +
		"     (agent): agent note\n" +
		"    user: " + strings.Repeat("é", 200) + "… [shortened; 50 characters not shown]\n"
	completions := r.host.Calls.Completions()
	requireEqual(t, len(completions), 1)
	requireEqual(t, completions[0].Result.Text, want)
}

func TestPendingRenderingOfOneThread(t *testing.T) {
	r := newRig(t)
	r.openWaits(ownerOne, 1)
	r.post(t, ownerOne, lineComment("hello"))
	want := "1 review thread needs your attention. Reply to or resolve each one.\n" +
		"id  file:lines  side  state  messages\n" +
		"id-1  a.go:3-3  right  unresolved  1\n" +
		"    ana: hello\n"
	completions := r.host.Calls.Completions()
	requireEqual(t, len(completions), 1)
	requireEqual(t, completions[0].Result.Text, want)
}

func TestShortMultibyteBodiesAreNotTruncated(t *testing.T) {
	r := newRig(t)
	r.openWaits(ownerOne, 1)
	body := strings.Repeat("é", 150)
	r.post(t, ownerOne, lineComment(body))
	completions := r.host.Calls.Completions()
	requireEqual(t, len(completions), 1)
	requireEqual(t, strings.Contains(completions[0].Result.Text, body+"\n"), true)
}
