package slot

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot"
	"github.com/char2cs/crowbar/api/internal/app/model/slotview"
)

type slotter struct {
	puller Puller
}

func (s *slotter) Slots(
	ctx context.Context,
	space string,
	folder string,
	surface string,
	mode string,
) (
	views []slotview.View,
	err error,
) {
	if surface != NewThreadFooter {
		return nil, fmt.Errorf("%w: %q", ErrUnknownSlot, surface)
	}
	if space == "" {
		return nil, ErrSlotSpace
	}
	contributions, err := s.puller.Pull(ctx, slot.Query{Space: space, Folder: folder, Mode: mode})
	if errors.Is(err, slot.ErrUnknownFolder) {
		return nil, fmt.Errorf("%w: %s", ErrSlotFolderGone, folder)
	}
	if err != nil {
		return nil, fmt.Errorf("extension: slots %s: %w", surface, err)
	}
	views = make([]slotview.View, 0, len(contributions))
	for _, contribution := range contributions {
		views = append(views, slotViewOf(contribution))
	}
	return views, nil
}

func New(
	puller Puller,
) Slot {
	return &slotter{puller: puller}
}
