package testkit

func At(
	value any,
	path ...any,
) any {
	for _, key := range path {
		value = descend(value, key)
	}
	return value
}

func descend(
	value any,
	key any,
) any {
	switch step := key.(type) {
	case string:
		object, _ := value.(map[string]any)
		return object[step]
	case int:
		list, _ := value.([]any)
		return element(list, step)
	}
	return nil
}

func element(
	list []any,
	index int,
) any {
	if index >= len(list) {
		return nil
	}
	return list[index]
}
