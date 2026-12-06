package main

import (
	"fmt"
	"regexp"
)

const matcherPattern = "^(?:%s)$"

type Registration struct {
	Matcher string
	Hook    Hook
}

func (r Registration) Applies(
	target string,
) bool {
	if r.Matcher == "" {
		return true
	}
	matched, err := regexp.MatchString(fmt.Sprintf(matcherPattern, r.Matcher), target)
	return err == nil && matched
}
