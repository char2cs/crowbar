package manifestfetch

import "context"

type HTTPFetcher interface {
	Fetch(
		ctx context.Context,
		url string,
	) (
		body []byte,
		err error,
	)
}
