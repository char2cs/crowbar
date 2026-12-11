package operation

import repooperation "github.com/char2cs/crowbar/api/internal/app/repository/operation"

type usecase struct {
	reader    repooperation.Reader
	settler   repooperation.Settler
	dismisser repooperation.Dismisser
	retrier   Retrier
}
