package dismissal

import (
	repooperation "github.com/char2cs/crowbar/api/internal/app/repository/operation"
)

func New(
	dismisser repooperation.Dismisser,
) Dismisser {
	return &dismissService{dismisser: dismisser}
}
