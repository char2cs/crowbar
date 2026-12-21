package injection_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/injection"
)

func TestInjectionsConsumeTheRecordedDocumentOnce(t *testing.T) {
	cases := []struct {
		name      string
		docs      []string
		text      string
		remainder string
		found     bool
	}{
		{"nothing recorded", nil, "hello", "hello", false},
		{"empty text", []string{"doc"}, "", "", false},
		{"text without the document", []string{"doc"}, "hello", "hello", false},
		{"the document alone", []string{"doc"}, "doc", "", true},
		{"the document then the prompt", []string{"doc"}, "doc\n\n  hello  ", "hello", true},
		{"the document inside a wrapper", []string{"doc"}, "<tag>doc\n\nhello", "hello", true},
		{"an empty document is not recorded", []string{""}, "hello", "hello", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			injections := injection.NewRegistry()
			injections.RecordInjection("r1", tc.docs...)

			remainder, found := injections.ConsumeInjectedPrefix("r1", tc.text)

			assert.Equal(t, tc.remainder, remainder)
			assert.Equal(t, tc.found, found)
		})
	}
}

func TestInjectionsAreConsumedOncePerRunner(t *testing.T) {
	injections := injection.NewRegistry()
	injections.RecordInjection("r1", "doc")

	_, other := injections.ConsumeInjectedPrefix("r2", "doc")
	_, first := injections.ConsumeInjectedPrefix("r1", "doc")
	_, second := injections.ConsumeInjectedPrefix("r1", "doc")

	assert.False(t, other)
	assert.True(t, first)
	assert.False(t, second)
}

func TestInjectionsForgetARunner(t *testing.T) {
	injections := injection.NewRegistry()
	injections.RecordInjection("r1", "doc")

	injections.ForgetRunner("r1")

	_, found := injections.ConsumeInjectedPrefix("r1", "doc")
	assert.False(t, found)
}
