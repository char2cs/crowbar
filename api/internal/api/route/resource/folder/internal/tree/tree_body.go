package tree

import (
	"github.com/char2cs/crowbar/api/internal/app/model/spaceview"
)

type treeBody struct {
	spaceview.Tree
	Rev     int64       `json:"rev"`
	Offsets offsetsBody `json:"offsets"`
}
