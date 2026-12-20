package net

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake/pair"
)

type Response struct {
	Status  uint16
	Headers []pair.Pair
	Body    []byte
}
