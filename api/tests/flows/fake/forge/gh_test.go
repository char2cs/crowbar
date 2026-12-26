package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

const pullRequests = `{
 "protected": ["main", "release/1.0"],
 "user": {"login": "rig", "name": "Rig User", "avatar_url": "https://avatars/rig"},
 "pull_requests": [
  {"number": 1, "headRefName": "feature", "state": "OPEN", "url": "u1"},
  {"number": 2, "headRefName": "feature", "state": "MERGED", "url": "u2"},
  {"number": 3, "headRefName": "other", "state": "CLOSED", "url": "u3"}
 ]
}`

func TestGh(t *testing.T) {
	tests := []struct {
		name   string
		files  map[string]string
		args   []string
		stdout string
	}{
		{
			name:   "user from fixture",
			files:  map[string]string{"pull-requests.json": pullRequests},
			args:   []string{"api", "user"},
			stdout: `{"login":"rig","name":"Rig User","avatar_url":"https://avatars/rig"}` + "\n",
		},
		{
			name:   "user defaults to the seed identity",
			args:   []string{"api", "user"},
			stdout: `{"login":"crowbar-seed","name":"Crowbar Seed","avatar_url":""}` + "\n",
		},
		{
			name:   "protected branches from fixture",
			files:  map[string]string{"pull-requests.json": pullRequests},
			args:   []string{"api", "repos/o/r/branches", "--jq", ".[].name"},
			stdout: "main\nrelease/1.0\n",
		},
		{
			name:   "protected branches default to main",
			args:   []string{"api", "repos/o/r/branches"},
			stdout: "main\n",
		},
		{
			name:   "avatar of the repository",
			files:  map[string]string{"pull-requests.json": pullRequests},
			args:   []string{"api", "repos/o/r"},
			stdout: "https://avatars/rig\n",
		},
		{
			name:   "open requests for a head by default",
			files:  map[string]string{"pull-requests.json": pullRequests},
			args:   []string{"pr", "list", "--head", "feature", "--json", "number,state"},
			stdout: `[{"number":1,"state":"OPEN"}]` + "\n",
		},
		{
			name:   "all states for a head",
			files:  map[string]string{"pull-requests.json": pullRequests},
			args:   []string{"pr", "list", "--head", "feature", "--state", "all", "--json", "number"},
			stdout: `[{"number":1},{"number":2}]` + "\n",
		},
		{
			name:   "state is matched case-insensitively",
			files:  map[string]string{"pull-requests.json": pullRequests},
			args:   []string{"pr", "list", "--state", "merged", "--json", "number"},
			stdout: `[{"number":2}]` + "\n",
		},
		{
			name:   "unknown field is null",
			files:  map[string]string{"pull-requests.json": pullRequests},
			args:   []string{"pr", "list", "--head", "other", "--state", "closed", "--json", "number,title"},
			stdout: `[{"number":3,"title":null}]` + "\n",
		},
		{
			name:   "no fixture lists nothing",
			args:   []string{"pr", "list", "--json", "number"},
			stdout: "[]\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := invoke(t, "gh", tt.files, tt.args...)
			require.Equal(t, outcome{stdout: tt.stdout}, got)
		})
	}
}
