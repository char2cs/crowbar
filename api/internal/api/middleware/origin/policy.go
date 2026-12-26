package origin

type Policy func(origin, requestHost string) bool

func (p Policy) Allowed(
	origin string,
	requestHost string,
) bool {
	return p(origin, requestHost)
}
