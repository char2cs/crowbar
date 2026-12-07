package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

const mergeRequests = `{
 "protected": ["main", "release/1.0"],
 "merge_requests": [
  {"iid": 1, "source_branch": "feature", "state": "opened", "web_url": "u1"},
  {"iid": 2, "source_branch": "feature", "state": "merged", "web_url": "u2"},
  {"iid": 3, "source_branch": "other", "state": "closed", "web_url": "u3"}
 ]
}`

func TestGlab(t *testing.T) {
	tests := []struct {
		name   string
		files  map[string]string
		args   []string
		stdout string
	}{
		{
			name:   "protected branches from fixture",
			files:  map[string]string{"merge-requests.json": mergeRequests},
			args:   []string{"api", "projects/1/protected_branches"},
			stdout: "main\nrelease/1.0\n",
		},
		{
			name:   "protected branches default to main",
			args:   []string{"api", "projects/1/protected_branches"},
			stdout: "main\n",
		},
		{
			name:   "other api paths answer empty",
			files:  map[string]string{"merge-requests.json": mergeRequests},
			args:   []string{"api", "user"},
			stdout: "\n",
		},
		{
			name:   "all states by default",
			files:  map[string]string{"merge-requests.json": mergeRequests},
			args:   []string{"mr", "list"},
			stdout: `[{"iid":1,"source_branch":"feature","state":"opened","web_url":"u1"},{"iid":2,"source_branch":"feature","state":"merged","web_url":"u2"},{"iid":3,"source_branch":"other","state":"closed","web_url":"u3"}]` + "\n",
		},
		{
			name:   "source branch and state",
			files:  map[string]string{"merge-requests.json": mergeRequests},
			args:   []string{"mr", "list", "--source-branch", "feature", "--state", "merged"},
			stdout: `[{"iid":2,"source_branch":"feature","state":"merged","web_url":"u2"}]` + "\n",
		},
		{
			name:   "no match lists nothing",
			files:  map[string]string{"merge-requests.json": mergeRequests},
			args:   []string{"mr", "list", "--source-branch", "absent"},
			stdout: "[]\n",
		},
		{
			name:   "no fixture lists nothing",
			args:   []string{"mr", "list"},
			stdout: "[]\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := invoke(t, "glab", tt.files, tt.args...)
			require.Equal(t, outcome{stdout: tt.stdout}, got)
		})
	}
}
