package port

type Space interface {
	Roots(spaceID string) (
		roots []string,
		err error,
	)
}
