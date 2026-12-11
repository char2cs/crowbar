package operation

import repooperation "github.com/char2cs/crowbar/api/internal/app/repository/operation"

func New(
	reader repooperation.Reader,
	settler repooperation.Settler,
	dismisser repooperation.Dismisser,
	retrier Retrier,
) (
	Reader,
	Controller,
	Dismisser,
) {
	return newUsecase(reader, settler, dismisser, retrier)
}

func newUsecase(
	reader repooperation.Reader,
	settler repooperation.Settler,
	dismisser repooperation.Dismisser,
	retrier Retrier,
) (
	r Reader,
	c Controller,
	d Dismisser,
) {
	u := &usecase{reader: reader, settler: settler, dismisser: dismisser, retrier: retrier}
	return u, u, u
}
