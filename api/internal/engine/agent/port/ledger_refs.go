package port

import "context"

type LedgerRefs interface {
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
