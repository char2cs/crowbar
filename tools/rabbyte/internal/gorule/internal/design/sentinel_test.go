package design_test

import (
	"testing"

	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/design"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/gorule/internal/ruletest"
)

func TestSentinel(t *testing.T) {
	ruletest.RunPackageCases(t, design.Sentinel, []ruletest.Case{
		{
			Name: "sentinel apart from its error type",
			Files: map[string]string{
				"not_found_error.go": "package p\n\ntype NotFoundError struct{}\n",
				"errors.go":          "package p\n\nvar ErrNotFound = errors.New(\"x\")\n",
			},
			Want: []string{"errors.go:3"},
		},
		{
			Name: "sentinel beside its error type",
			Files: map[string]string{
				"not_found_error.go": "package p\n\ntype NotFoundError struct{}\n\nvar ErrNotFound = errors.New(\"x\")\n",
			},
		},
		{
			Name:  "sentinel without an error type",
			Files: map[string]string{"errors.go": "package p\n\nvar ErrClosed = errors.New(\"x\")\n"},
		},
		{
			Name: "unrelated error type",
			Files: map[string]string{
				"parse_error.go": "package p\n\ntype ParseError struct{}\n",
				"errors.go":      "package p\n\nvar ErrClosed = errors.New(\"x\")\n",
			},
		},
	})
}
