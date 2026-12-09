package tool

import (
	"fmt"
	"strings"
)

const (
	threadHeader      = "id  file:lines  side  state  messages\n"
	noThreads         = "No review threads."
	allMessages       = 0
	cappedMessageList = 4
	maxMessageChars   = 200
	bodyIndent        = "      "
	generalWhere      = "general comment"
	generalSide       = "-"
	stateResolved     = "resolved"
	stateUnresolved   = "unresolved"
	defaultAuthor     = "user"
	agentSuffix       = " (agent)"
	singularNoun      = "thread needs"
	pluralNoun        = "threads need"
	pendingHead       = "%d review %s your attention. Reply to or resolve each one.\n"
	threadLine        = "%s  %s  %s  %s  %d\n"
	messageLine       = "    %s: %s\n"
	truncatedBody     = "%s… [shortened; %d characters not shown]"
	elidedLine        = "    ... %d middle replies not shown (root + %d most recent below); " +
		"call list_review_threads with threadId=%s for every message\n"
)

func renderThreads(threads []Thread) string {
	if len(threads) == 0 {
		return noThreads
	}
	var out strings.Builder
	out.WriteString(threadHeader)
	for _, thread := range threads {
		writeThread(&out, thread, cappedMessageList)
	}
	return out.String()
}

func renderThread(thread Thread) string {
	var out strings.Builder
	out.WriteString(threadHeader)
	writeThread(&out, thread, allMessages)
	return out.String()
}

func renderPending(threads []Thread) string {
	noun := pluralNoun
	if len(threads) == 1 {
		noun = singularNoun
	}
	var out strings.Builder
	fmt.Fprintf(&out, pendingHead, len(threads), noun)
	for _, thread := range threads {
		out.WriteString(renderThread(thread))
	}
	return out.String()
}

func writeThread(
	out *strings.Builder,
	thread Thread,
	messageCap int,
) {
	where, side := fmt.Sprintf("%s:%d-%d", thread.FilePath, thread.StartLine, thread.EndLine), string(thread.Side)
	if thread.FilePath == "" {
		where, side = generalWhere, generalSide
	}
	fmt.Fprintf(out, threadLine, thread.ID, where, side, stateOf(thread), len(thread.Messages))
	shown, elided := cappedMessages(thread.Messages, messageCap)
	if elided > 0 {
		fmt.Fprintf(out, elidedLine, elided, messageCap-1, thread.ID)
	}
	for _, message := range shown {
		fmt.Fprintf(out, messageLine, authorOf(message), indentBody(truncateBody(message.Body)))
	}
}

func stateOf(thread Thread) string {
	if thread.IsResolved {
		return stateResolved
	}
	return stateUnresolved
}

func authorOf(message Message) string {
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
	if len(body) <= maxMessageChars {
		return body
	}
	runes := []rune(body)
	if len(runes) <= maxMessageChars {
		return body
	}
	return fmt.Sprintf(truncatedBody, string(runes[:maxMessageChars]), len(runes)-maxMessageChars)
}

func cappedMessages(
	messages []Message,
	messageCap int,
) (
	kept []Message,
	elided int,
) {
	if messageCap <= allMessages || len(messages) <= messageCap {
		return messages, 0
	}
	tail := messages[len(messages)-(messageCap-1):]
	kept = append([]Message{messages[0]}, tail...)
	return kept, len(messages) - len(kept)
}
