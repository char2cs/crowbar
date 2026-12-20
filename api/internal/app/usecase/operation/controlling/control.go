package controlling

import (
	repooperation "github.com/char2cs/crowbar/api/internal/app/repository/operation"
)

func New(
	settler repooperation.Settler,
	retrier Retrier,
) Controller {
	return &controlService{settler: settler, retrier: retrier}
}
