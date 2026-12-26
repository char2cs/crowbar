package net

import (
	"github.com/char2cs/crowbar/extensions/git/tests/fake/view"
)

type Response struct {
	Status  uint16
	Headers []view.Pair
	Body    []byte
}
