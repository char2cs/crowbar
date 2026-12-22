package net

import (
	"github.com/char2cs/crowbar/extensions/git/tests/fake/view"
)

type Request struct {
	Method    string
	URL       string
	Headers   []view.Pair
	Body      []byte
	TimeoutMs *uint32
}
