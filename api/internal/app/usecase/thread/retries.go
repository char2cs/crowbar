package thread

import "context"

type Retries interface {
	Retry(
		ctx context.Context,
		id string,
	) error
}
