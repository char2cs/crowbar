//go:build testhooks

package proxy

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFaultRule_Matches(
	t *testing.T,
) {
	rule := &faultRule{method: http.MethodDelete, segments: []string{"", "v1", "spaces", "{spaceId}"}, status: 502, remaining: 1}
	spent := &faultRule{method: http.MethodDelete, segments: rule.segments}
	tests := []struct {
		name   string
		rule   *faultRule
		method string
		path   string
		want   bool
	}{
		{name: "a literal and a placeholder", rule: rule, method: http.MethodDelete, path: "/v1/spaces/p1", want: true},
		{name: "other method", rule: rule, method: http.MethodGet, path: "/v1/spaces/p1"},
		{name: "other length", rule: rule, method: http.MethodDelete, path: "/v1/spaces"},
		{name: "other literal", rule: rule, method: http.MethodDelete, path: "/v1/threads/p1"},
		{name: "spent", rule: spent, method: http.MethodDelete, path: "/v1/spaces/p1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.rule.matches(tt.method, tt.path))
		})
	}
}
