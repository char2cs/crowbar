package provisioning

import "context"

type Failer interface {
	Run(
		ctx context.Context,
		id string,
		cause error,
	) error
}
