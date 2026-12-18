package spy

func One[T any](
	_ []T,
) []T {
	return make([]T, 1)
}
