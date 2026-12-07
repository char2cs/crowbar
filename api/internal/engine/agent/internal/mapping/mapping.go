package mapping

func resolve(
	doc map[string]any,
	paths Expr,
) (
	value any,
	found bool,
) {
	if len(paths) == 1 {
		return paths[0].read(doc)
	}
	for _, branch := range paths {
		candidate, ok := branch.read(doc)
		if !ok {
			continue
		}
		if !isEmpty(candidate) {
			return candidate, true
		}
		if !found {
			value, found = candidate, true
		}
	}
	return value, found
}

func isEmpty(value any) bool {
	switch typed := value.(type) {
	case nil:
		return true
	case string:
		return typed == ""
	default:
		return false
	}
}

func Present(
	doc map[string]any,
	paths Expr,
) bool {
	_, found := resolve(doc, paths)
	return found
}

func IsNull(
	doc map[string]any,
	paths Expr,
) bool {
	value, found := resolve(doc, paths)
	return found && value == nil
}

func String(
	doc map[string]any,
	paths Expr,
) string {
	value, _ := resolve(doc, paths)
	text, _ := value.(string)
	return text
}

func Bool(
	doc map[string]any,
	paths Expr,
) (
	bool,
	bool,
) {
	value, _ := resolve(doc, paths)
	flag, isBool := value.(bool)
	return flag, isBool
}
