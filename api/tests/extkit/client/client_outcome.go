package client

import (
	"errors"
	"net/http"
)

func refusalOf(
	err error,
) (
	refusal *CallError,
) {
	if !errors.As(err, &refusal) || refusal.Status >= http.StatusInternalServerError {
		return nil
	}
	return refusal
}

func SameOutcome(
	first error,
	second error,
) (
	same bool,
) {
	if first == nil || second == nil {
		return first == nil && second == nil
	}
	a, b := refusalOf(first), refusalOf(second)
	return a != nil && b != nil && a.Status == b.Status && a.Code == b.Code
}
