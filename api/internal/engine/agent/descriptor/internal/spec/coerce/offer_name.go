package coerce

func OfferName(offer any) string {
	switch value := offer.(type) {
	case string:
		return value
	case map[string]any:
		return soleKey(value)
	}
	return ""
}

func soleKey(fields map[string]any) string {
	if len(fields) != 1 {
		return ""
	}
	for name := range fields {
		return name
	}
	return ""
}
