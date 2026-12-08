package rule

import "slices"

func anyBlank(values ...string) bool {
	return slices.Contains(values, "")
}

func allBlank(values ...string) bool {
	for _, value := range values {
		if value != "" {
			return false
		}
	}
	return true
}
