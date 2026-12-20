package reading

import (
	repooperation "github.com/char2cs/crowbar/api/internal/app/repository/operation"
)

func New(
	reader repooperation.Reader,
) Reader {
	return &readService{reader: reader}
}
