package token

type Issuer interface {
	Issue(
		id string,
		owner string,
		servers []string,
	) (
		string,
		error,
	)
	Ensure(
		id string,
		owner string,
		servers []string,
	) (
		string,
		error,
	)
	RevokeOwner(
		owner string,
	)
}
