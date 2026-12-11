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
