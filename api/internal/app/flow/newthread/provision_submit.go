package newthread

import "context"

type ProvisionSubmit interface {
	Run(
		ctx context.Context,
		in SubmitInput,
	) (
		SubmitOutcome,
		error,
	)
}
