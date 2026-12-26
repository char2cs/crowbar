package credential

type Verifier interface {
	VerifyRunner(
		token string,
		server string,
	) (
		string,
		error,
	)
	VerifyHook(
		token string,
		runnerID string,
	) error
	VerifyRelay(
		token string,
		server string,
	) (
		string,
		error,
	)
}
