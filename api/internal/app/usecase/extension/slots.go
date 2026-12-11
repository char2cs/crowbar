package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const SlotNewThreadFooter = "new-thread.footer"

var (
	ErrUnknownSlot    = problem.New(problem.NotFound, "slot not found")
	ErrSlotSpace      = problem.New(problem.InvalidArgument, "slot space is required")
	ErrSlotFolderGone = problem.New(problem.InvalidArgument, "slot folder does not exist")
)

type Slots interface {
	Slots(
		ctx context.Context,
		space string,
		folder string,
		slot string,
		mode string,
	) (
		views []model.SlotView,
		err error,
	)
}

func NewSlots(
	puller SlotPuller,
) Slots {
	return &slotter{puller: puller}
}
