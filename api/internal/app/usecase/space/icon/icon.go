package icon

import (
	repospace "github.com/char2cs/crowbar/api/internal/app/repository/space"
)

func New(
	icons repospace.Icons,
) Icons {
	return &iconService{icons: icons}
}
