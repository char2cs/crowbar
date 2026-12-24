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
	Retire(
		owner string,
	) []string
	RevokeOwner(
		owner string,
	)
}
