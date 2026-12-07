package mapping

import "time"

func Time(
	doc map[string]any,
	paths Expr,
) (
	time.Time,
	bool,
) {
	if seconds, ok := Float(doc, paths); ok {
		return time.Unix(int64(seconds), 0).UTC(), true
	}
	return parseRFC3339(String(doc, paths))
}

func parseRFC3339(raw string) (
	time.Time,
	bool,
) {
	if raw == "" {
		return time.Time{}, false
	}
	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}, false
	}
	return parsed, true
}
