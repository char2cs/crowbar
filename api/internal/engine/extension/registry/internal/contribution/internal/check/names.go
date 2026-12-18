package check

import "slices"

func Names(
	key string,
	names []string,
	allowed ...string,
) error {
	for _, name := range names {
		if !slices.Contains(allowed, name) {
			return OneOf(key, name, allowed...)
		}
	}
	return Duplicate(key, names)
}

func Duplicate(
	key string,
	values []string,
) error {
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		if _, repeated := seen[value]; repeated {
			return Rejectf(key, reasonDup, value)
		}
		seen[value] = struct{}{}
	}
	return nil
}
