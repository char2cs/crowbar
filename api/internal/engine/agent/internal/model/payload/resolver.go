package payload

type Resolver[E any] func(
	doc map[string]any,
	expr E,
) (
	any,
	bool,
)
