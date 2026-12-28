package viewed

type edit func(
	held map[string]string,
	marks map[string]string,
)

func put(
	held map[string]string,
	marks map[string]string,
) {
	for path, signature := range marks {
		held[path] = signature
	}
}

func drop(
	held map[string]string,
	marks map[string]string,
) {
	for path := range marks {
		delete(held, path)
	}
}

func fill(
	held map[string]string,
	marks map[string]string,
) {
	for path, signature := range marks {
		if _, newer := held[path]; !newer {
			held[path] = signature
		}
	}
}
