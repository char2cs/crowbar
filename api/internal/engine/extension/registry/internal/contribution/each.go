package contribution

func each[T any, U any](
	items []T,
	convert func(T) U,
) (
	converted []U,
) {
	for _, item := range items {
		converted = append(converted, convert(item))
	}
	return converted
}
