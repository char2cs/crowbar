package prompt

import "context"

type Selections interface {
	SetSelection(
		ctx context.Context,
		id string,
		model string,
		effort string,
	) error
}
