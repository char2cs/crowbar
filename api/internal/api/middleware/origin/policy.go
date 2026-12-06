package origin

type Policy func(origin string, requestHost string) bool

func (p Policy) Allowed(
	origin string,
	requestHost string,
) bool {
	return p(origin, requestHost)
}
