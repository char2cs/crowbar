package retry

type Retrier struct {
	deps Deps
}

func New(
	deps Deps,
) *Retrier {
	return &Retrier{deps: deps}
}
