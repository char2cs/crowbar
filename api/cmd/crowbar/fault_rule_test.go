//go:build testhooks

package main

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFaultRule_Matches(
	t *testing.T,
) {
	rule := &faultRule{method: http.MethodDelete, segments: []string{"", "v0", "projects", "{projectId}"}, status: 502, remaining: 1}
	spent := &faultRule{method: http.MethodDelete, segments: rule.segments}
	tests := []struct {
		name   string
		rule   *faultRule
		method string
		path   string
		want   bool
	}{
		{name: "a literal and a placeholder", rule: rule, method: http.MethodDelete, path: "/v0/projects/p1", want: true},
		{name: "other method", rule: rule, method: http.MethodGet, path: "/v0/projects/p1"},
		{name: "other length", rule: rule, method: http.MethodDelete, path: "/v0/projects"},
		{name: "other literal", rule: rule, method: http.MethodDelete, path: "/v0/threads/p1"},
		{name: "spent", rule: spent, method: http.MethodDelete, path: "/v0/projects/p1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.rule.matches(tt.method, tt.path))
		})
	}
}
