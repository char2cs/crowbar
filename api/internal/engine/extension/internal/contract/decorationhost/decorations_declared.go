package decorationhost

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type DecorationsDeclared interface {
	Owns(
		owner extension.ID,
		panel string,
	) bool

	Draws(
		owner extension.ID,
		surface string,
	) bool

	Names(
		owner extension.ID,
		id string,
	) bool
}
