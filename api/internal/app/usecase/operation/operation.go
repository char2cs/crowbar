package operation

import (
	repooperation "github.com/char2cs/crowbar/api/internal/app/repository/operation"
	"github.com/char2cs/crowbar/api/internal/app/usecase/operation/controlling"
	"github.com/char2cs/crowbar/api/internal/app/usecase/operation/dismissal"
	"github.com/char2cs/crowbar/api/internal/app/usecase/operation/reading"
)

func New(
	reader repooperation.Reader,
	settler repooperation.Settler,
	dismisser repooperation.Dismisser,
	retrier controlling.Retrier,
) (
	reading.Reader,
	controlling.Controller,
	dismissal.Dismisser,
) {
	return reading.New(reader), controlling.New(settler, retrier), dismissal.New(dismisser)
}
