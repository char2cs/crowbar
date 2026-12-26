package problem

import (
	"errors"
	"strings"
)

type cursor struct {
	outer error
	node  error
	said  string
	done  bool
}

func answered(
	said string,
) cursor {
	return cursor{said: said, done: true}
}

func messageOf(
	err error,
) string {
	at := cursor{node: err}
	for !at.done {
		at = at.advance(err)
	}
	return at.said
}

func (c cursor) advance(
	root error,
) cursor {
	if c.outer != nil && isSentinel(c.node) {
		return answered(c.outer.Error())
	}
	if coded, ok := asCoded(c.node); ok {
		return c.coded(coded)
	}
	if tool, ok := asDetailer(c.node); ok {
		return c.detailed(root, tool)
	}
	if joiner, ok := asJoiner(c.node); ok {
		return c.joined(root, joiner)
	}
	return c.descend(root)
}

func (c cursor) coded(
	coded *Error,
) cursor {
	if coded.Message != "" {
		return answered(withCause(coded.Message, coded.Err))
	}
	if coded.Err == nil {
		return answered(internalMessage)
	}
	return cursor{outer: c.node, node: coded.Err}
}

func (c cursor) detailed(
	root error,
	tool Detailer,
) cursor {
	detail := strings.TrimSpace(tool.Detail())
	if detail != "" {
		return answered(detail)
	}
	return c.descend(root)
}

func (c cursor) joined(
	root error,
	joiner interface{ Unwrap() []error },
) cursor {
	said, ok := joinedMessage(c.node, joiner.Unwrap())
	if ok {
		return answered(said)
	}
	return c.descend(root)
}

func (c cursor) descend(
	root error,
) cursor {
	inner := errors.Unwrap(c.node)
	if inner == nil || !named(inner) {
		return answered(orInternal(withDetails(root)))
	}
	if !strings.HasSuffix(c.node.Error(), inner.Error()) {
		return answered(orInternal(withDetails(c.node)))
	}
	return cursor{outer: c.node, node: inner}
}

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
