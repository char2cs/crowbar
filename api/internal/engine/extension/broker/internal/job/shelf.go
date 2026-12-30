package job

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/job/internal/keep"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
)

type Shelf = keep.Shelf

func NewShelf(
	directory string,
) (
	shelf Shelf,
	err error,
) {
	return keep.New(directory, quota.JobOutputMax)
}
