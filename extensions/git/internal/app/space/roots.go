package space

type Roots interface {
	Roots(spaceID string) (roots []string, err error)
}
