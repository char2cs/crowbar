package creation

import (
	repospace "github.com/char2cs/crowbar/api/internal/app/repository/space"
)

func New(
	creator repospace.Creator,
	roots Roots,
) Creator {
	return &createService{creator: creator, roots: roots}
}
