package operation

import (
	repooperation "github.com/char2cs/crowbar/api/internal/app/repository/operation"
	"github.com/char2cs/crowbar/api/internal/app/usecase/operation/control"
	"github.com/char2cs/crowbar/api/internal/app/usecase/operation/dismiss"
	"github.com/char2cs/crowbar/api/internal/app/usecase/operation/read"
)

func New(
	reader repooperation.Reader,
	settler repooperation.Settler,
	dismisser repooperation.Dismisser,
	retrier control.Retrier,
) (
	read.Reader,
	control.Controller,
	dismiss.Dismisser,
) {
	return read.New(reader), control.New(settler, retrier), dismiss.New(dismisser)
}
