package doc

import "context"

type Admitter interface {
	Admit(
		ctx context.Context,
		path string,
	) error
}
