package manifestdoc

import "context"

type ManifestFetcher interface {
	Fetch(
		ctx context.Context,
		url string,
	) (
		[]byte,
		error,
	)
}
