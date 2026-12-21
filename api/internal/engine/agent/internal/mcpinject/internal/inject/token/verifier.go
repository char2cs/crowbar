package token

type Verifier interface {
	Verify(
		token string,
		server string,
	) (
		string,
		error,
	)
	VerifyID(
		token string,
		id string,
	) error
}
