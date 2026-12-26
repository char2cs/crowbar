package pointer_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/browser/pointer"
)

func TestResolvedItem_Describe(t *testing.T) {
	item := pointer.ResolvedItem{Found: true, Ref: "e1", Text: "body", HTML: "<p>"}
	tests := []struct {
		detail string
		want   string
	}{
		{detail: pointer.DetailRefs, want: "found e1 (selector)"},
		{detail: pointer.DetailText, want: "found e1 (selector)\n  text: body"},
		{detail: pointer.DetailHTML, want: "found e1 (selector)\n  html: <p>"},
		{detail: pointer.DetailStyles, want: "found e1 (selector)"},
	}
	for _, tc := range tests {
		t.Run(tc.detail, func(t *testing.T) {
			assert.Equal(t, tc.want, item.Describe(tc.detail))
		})
	}
}
