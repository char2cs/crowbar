package render

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/discussion"
)

const (
	threadHeader      = "id  file:lines  side  state  messages\n"
	bodyIndent        = "      "
	maxBodyChars      = 200
	generalWhere      = "general comment"
	generalSide       = "-"
	stateResolved     = "resolved"
	stateUnresolved   = "unresolved"
	defaultAuthor     = "user"
	agentSuffix       = " (agent)"
	singularNoun      = "thread needs"
	pluralNoun        = "threads need"
	pendingHeadFormat = "%d review %s your attention. Reply to or resolve each one.\n"
	threadLineFormat  = "%s  %s  %s  %s  %d\n"
	messageLineFormat = "    %s: %s\n"
	truncatedFormat   = "%s… [shortened; %d characters not shown]"
)

func RenderPending(threads []discussion.Thread) string {
	noun := pluralNoun
	if len(threads) == 1 {
		noun = singularNoun
	}
	var out strings.Builder
	fmt.Fprintf(&out, pendingHeadFormat, len(threads), noun)
	for _, thread := range threads {
		out.WriteString(renderThread(thread))
	}
	return out.String()
}

func renderThread(thread discussion.Thread) string {
	var out strings.Builder
	out.WriteString(threadHeader)
	where, side := fmt.Sprintf("%s:%d-%d", thread.FilePath, thread.StartLine, thread.EndLine), string(thread.Side)
	if thread.FilePath == "" {
		where, side = generalWhere, generalSide
	}
	fmt.Fprintf(&out, threadLineFormat, thread.ID, where, side, stateOf(thread), len(thread.Messages))
	for _, message := range thread.Messages {
		fmt.Fprintf(&out, messageLineFormat, authorOf(message), indentBody(truncateBody(message.Body)))
	}
	return out.String()
}

func stateOf(thread discussion.Thread) string {
	if thread.IsResolved() {
		return stateResolved
	}
	return stateUnresolved
}

func authorOf(message discussion.Message) string {
	author := message.Author
	if author == "" && !message.IsAgent {
		author = defaultAuthor
	}
	if message.IsAgent {
		author += agentSuffix
	}
	return author
}

func indentBody(body string) string {
	normalized := strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\r", "\n")
	return strings.ReplaceAll(normalized, "\n", "\n"+bodyIndent)
}

func truncateBody(body string) string {
	if len(body) <= maxBodyChars {
		return body
	}
	runes := []rune(body)
	if len(runes) <= maxBodyChars {
		return body
	}
	return fmt.Sprintf(truncatedFormat, string(runes[:maxBodyChars]), len(runes)-maxBodyChars)
}
