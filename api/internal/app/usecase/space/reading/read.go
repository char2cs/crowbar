package reading

import (
	repospace "github.com/char2cs/crowbar/api/internal/app/repository/space"
)

func New(
	reader repospace.Reader,
	deletions Deletions,
) Reader {
	return &readService{reader: reader, deletions: deletions}
}
