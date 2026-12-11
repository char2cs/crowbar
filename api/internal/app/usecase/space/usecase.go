package space

import repospace "github.com/char2cs/crowbar/api/internal/app/repository/space"

type usecase struct {
	reader    repospace.Reader
	creator   repospace.Creator
	editor    repospace.Editor
	icons     repospace.Icons
	deleter   Deleter
	deletions Deletions
	roots     Roots
}
