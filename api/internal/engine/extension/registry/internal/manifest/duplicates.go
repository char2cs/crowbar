package manifest

func firstDuplicate(values []string) (
	duplicate string,
	found bool,
) {
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		if _, repeated := seen[value]; repeated {
			return value, true
		}
		seen[value] = struct{}{}
	}
	return "", false
}

func rejectDuplicate(
	key string,
	values []string,
) error {
	duplicate, found := firstDuplicate(values)
	if !found {
		return nil
	}
	return rejectf(key, reasonDuplicate, duplicate)
}
