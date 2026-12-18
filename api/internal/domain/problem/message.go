package problem

import "strings"

func named(
	err error,
) bool {
	return visit(err, func(node error) bool {
		return isCoded(node) || isDetailer(node) || isSentinel(node)
	})
}

func joinedMessage(
	node error,
	parts []error,
) (
	said string,
	ok bool,
) {
	texts := make([]string, len(parts))
	spoken := make([]string, len(parts))
	for i, part := range parts {
		texts[i], spoken[i] = part.Error(), messageOf(part)
	}
	if node.Error() != strings.Join(texts, ": ") {
		return "", false
	}
	return strings.Join(spoken, ": "), true
}

func isSentinel(
	err error,
) bool {
	coded, ok := asCoded(err)
	if ok && containsSentinel(coded) {
		return true
	}
	for _, f := range foreign() {
		if sameNode(err, f.err) {
			return true
		}
	}
	return false
}

func containsSentinel(
	coded *Error,
) bool {
	for _, sentinel := range sentinels() {
		if sentinel == coded {
			return true
		}
	}
	return false
}

func withCause(
	message string,
	cause error,
) string {
	if cause == nil || isSentinel(cause) {
		return message
	}
	if said := messageOf(cause); said != internalMessage {
		return message + ": " + said
	}
	return message
}

func withDetails(
	err error,
) (
	text string,
) {
	text = err.Error()
	visit(err, func(node error) bool {
		tool, ok := asDetailer(node)
		if !ok {
			return false
		}
		detail := strings.TrimSpace(tool.Detail())
		if detail != "" {
			text = strings.Replace(text, node.Error(), detail, 1)
		}
		return detail != ""
	})
	return text
}

func orInternal(
	message string,
) string {
	if strings.TrimSpace(message) == "" {
		return internalMessage
	}
	return message
}
