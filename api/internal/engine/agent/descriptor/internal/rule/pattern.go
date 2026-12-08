package rule

import (
	"fmt"
	"regexp"
	"slices"
)

func requireNamedGroup(
	pattern string,
	group string,
) error {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return fmt.Errorf("invalid regex: %w", err)
	}
	if slices.Contains(re.SubexpNames(), group) {
		return nil
	}
	return fmt.Errorf("regex must define named group %q", group)
}
