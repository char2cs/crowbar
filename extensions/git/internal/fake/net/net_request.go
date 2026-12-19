package net

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake/pair"
)

type NetRequest struct {
	Method    string
	URL       string
	Headers   []pair.Pair
	Body      []byte
	TimeoutMs *uint32
}
