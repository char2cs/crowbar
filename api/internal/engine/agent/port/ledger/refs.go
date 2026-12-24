package ledger

import "context"

type Refs interface {
	Sweep
	BlobRefs(
		ctx context.Context,
		chatID string,
	) (
		[]string,
		error,
	)
	RefsInUse(
		ctx context.Context,
		refs []string,
	) (
		map[string]bool,
		error,
	)
}
