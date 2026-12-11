package stream

import "context"

type SourceDocAdmitter interface {
	Admit(
		ctx context.Context,
		path string,
	) error
}
