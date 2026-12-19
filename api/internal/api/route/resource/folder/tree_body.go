package folder

import (
	"github.com/char2cs/crowbar/api/internal/app/model"
)

type treeBody struct {
	model.TreeView
	Rev     int64       `json:"rev"`
	Offsets offsetsBody `json:"offsets"`
}
