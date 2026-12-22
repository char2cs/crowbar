package slot

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/slotview"
)

const NewThreadFooter = "new-thread.footer"

type Slot interface {
	Slots(
		ctx context.Context,
		space string,
		folder string,
		slot string,
		mode string,
	) (
		views []slotview.View,
		err error,
	)
}
