package forge_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/forge"
)

const (
	repo        = "/repo"
	githubURL   = "https://github.com/acme/app.git"
	gitlabURL   = "git@gitlab.com:acme/app.git"
	remoteCall  = "git remote get-url origin"
	ghAuthCall  = "gh auth status"
	glabAuth    = "glab auth status"
	ghBranches  = "gh api repos/acme/app/branches --paginate --jq .[] | select(.protected) | .name"
	glabBranch  = "glab api projects/:id/protected_branches --jq .[].name"
	ghPRList    = "gh pr list --head feature --json number,state,url,title,baseRefName,headRefOid --state all"
	glabPRList  = "glab mr list --source-branch feature --state all --output json"
	ghOpenList  = "gh pr list --state open --limit 500 --json number,state,url,title,headRefName,baseRefName"
	glabOpen    = "glab mr list --state opened --output json"
	ghOwnerCall = "gh api repos/acme/app --jq .owner.avatar_url"
)

type scriptedExec struct {
	replies map[string]forge.Output
	errs    map[string]error
	calls   []forge.Call
}

func newScriptedExec() *scriptedExec {
	return &scriptedExec{replies: map[string]forge.Output{}, errs: map[string]error{}}
}

func keyOf(call forge.Call) string {
	return call.Tool + " " + strings.Join(call.Args, " ")
}

func (s *scriptedExec) Run(call forge.Call) (
	out forge.Output,
	err error,
) {
	s.calls = append(s.calls, call)
	key := keyOf(call)
	if failure, failing := s.errs[key]; failing {
		return forge.Output{}, failure
	}
	reply, scripted := s.replies[key]
	if !scripted {
		return forge.Output{}, errors.New("unscripted call: " + key)
	}
	return reply, nil
}

func (s *scriptedExec) ok(
	key string,
	stdout string,
) {
	s.replies[key] = forge.Output{Stdout: stdout}
}

func (s *scriptedExec) exit(
	key string,
	stderr string,
) {
	s.replies[key] = forge.Output{Stderr: stderr, ExitCode: 1}
}

func (s *scriptedExec) missing(key string) {
	s.errs[key] = errors.New("executable file not found")
}

func (s *scriptedExec) count(key string) (total int) {
	for _, call := range s.calls {
		if keyOf(call) == key {
			total++
		}
	}
	return total
}

type steppedClock struct {
	now time.Time
}

func (c *steppedClock) Now() time.Time {
	return c.now
}

func (c *steppedClock) advance(elapsed time.Duration) {
	c.now = c.now.Add(elapsed)
}

type recordedDebug struct {
	messages []string
}

func (d *recordedDebug) Debug(message string) {
	d.messages = append(d.messages, message)
}

type rig struct {
	exec  *scriptedExec
	clock *steppedClock
	debug *recordedDebug
	forge *forge.Forge
}

func newRig() *rig {
	exec := newScriptedExec()
	clock := &steppedClock{now: time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)}
	debug := &recordedDebug{}
	return &rig{
		exec:  exec,
		clock: clock,
		debug: debug,
		forge: forge.New(forge.Deps{Exec: exec, Clock: clock, Debug: debug}),
	}
}

func (r *rig) githubSignedIn() {
	r.exec.ok(remoteCall, githubURL+"\n")
	r.exec.ok(ghAuthCall, "")
	r.exec.ok(ghBranches, "")
}

func (r *rig) gitlabSignedIn() {
	r.exec.ok(remoteCall, gitlabURL+"\n")
	r.exec.ok(glabAuth, "")
	r.exec.ok(glabBranch, "")
}

func requireEqual(
	t *testing.T,
	got any,
	want any,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func requireNoError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCapability(t *testing.T) {
	cases := []struct {
		name  string
		setup func(r *rig)
		want  forge.Capability
	}{
		{"github signed in", func(r *rig) { r.githubSignedIn() }, forge.Capability{Kind: forge.KindGitHub, Enabled: true}},
		{"gitlab signed in", func(r *rig) { r.gitlabSignedIn() }, forge.Capability{Kind: forge.KindGitLab, Enabled: true}},
		{"github signed out", func(r *rig) {
			r.exec.ok(remoteCall, githubURL)
			r.exec.exit(ghAuthCall, "not logged in")
		}, forge.Capability{Kind: forge.KindGitHub}},
		{"gh missing", func(r *rig) {
			r.exec.ok(remoteCall, githubURL)
			r.exec.missing(ghAuthCall)
		}, forge.Capability{Kind: forge.KindGitHub}},
		{"unknown host", func(r *rig) { r.exec.ok(remoteCall, "https://bitbucket.org/a/b") }, forge.Capability{Kind: forge.KindNone}},
		{"no origin", func(r *rig) { r.exec.exit(remoteCall, "no such remote") }, forge.Capability{Kind: forge.KindNone}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			tc.setup(r)
			requireEqual(t, r.forge.Capability(repo), tc.want)
		})
	}
}

func TestPollOnView(t *testing.T) {
	openPR := `[{"number":4,"state":"OPEN","url":"https://github.com/acme/app/pull/4","title":"Add","baseRefName":"main","headRefOid":"abc"}]`
	cases := []struct {
		name      string
		setup     func(r *rig)
		branch    string
		want      forge.State
		wantErr   bool
		wantDebug int
	}{
		{
			name: "protected branch with pull request",
			setup: func(r *rig) {
				r.githubSignedIn()
				r.exec.ok(ghBranches, "main\nfeature\n")
				r.exec.ok(ghPRList, openPR)
			},
			branch: "feature",
			want: forge.State{Protected: true, PR: &forge.PRInfo{
				Number: 4, Status: "open", URL: "https://github.com/acme/app/pull/4", Title: "Add", TargetBranch: "main",
			}},
		},
		{
			name: "pull request lookup failure keeps protection",
			setup: func(r *rig) {
				r.githubSignedIn()
				r.exec.ok(ghBranches, "feature")
				r.exec.exit(ghPRList, "boom")
			},
			branch:    "feature",
			want:      forge.State{Protected: true},
			wantDebug: 1,
		},
		{
			name: "protected lookup failure",
			setup: func(r *rig) {
				r.githubSignedIn()
				r.exec.exit(ghBranches, "boom")
			},
			branch:  "feature",
			wantErr: true,
		},
		{
			name:   "signed out forge reports nothing",
			setup:  func(r *rig) { r.exec.ok(remoteCall, githubURL); r.exec.exit(ghAuthCall, "") },
			branch: "feature",
			want:   forge.State{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			tc.setup(r)
			got, err := r.forge.PollOnView(repo, tc.branch)
			requireEqual(t, err != nil, tc.wantErr)
			requireEqual(t, got, tc.want)
			requireEqual(t, len(r.debug.messages), tc.wantDebug)
		})
	}
}

func TestOpenPullRequests(t *testing.T) {
	cases := []struct {
		name  string
		setup func(r *rig)
		want  []forge.PRLink
	}{
		{
			name: "github",
			setup: func(r *rig) {
				r.githubSignedIn()
				r.exec.ok(ghOpenList, `[{"number":2,"state":"OPEN","url":"u2","title":"Two","headRefName":"b","baseRefName":"a"}]`)
			},
			want: []forge.PRLink{{Head: "b", Base: "a", Number: 2, Status: "open", URL: "u2", Title: "Two"}},
		},
		{
			name: "gitlab",
			setup: func(r *rig) {
				r.gitlabSignedIn()
				r.exec.ok(glabOpen, `[{"iid":7,"state":"opened","web_url":"u7","title":"Seven","source_branch":"x","target_branch":"y"}]`)
			},
			want: []forge.PRLink{{Head: "x", Base: "y", Number: 7, Status: "open", URL: "u7", Title: "Seven"}},
		},
		{
			name:  "cli failure",
			setup: func(r *rig) { r.githubSignedIn(); r.exec.exit(ghOpenList, "boom") },
		},
		{
			name:  "invalid json",
			setup: func(r *rig) { r.gitlabSignedIn(); r.exec.ok(glabOpen, "not json") },
		},
		{
			name:  "signed out",
			setup: func(r *rig) { r.exec.ok(remoteCall, gitlabURL); r.exec.exit(glabAuth, "") },
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			tc.setup(r)
			requireEqual(t, r.forge.OpenPullRequests(repo), tc.want)
		})
	}
}

func TestOwnerAvatarURL(t *testing.T) {
	cases := []struct {
		name  string
		setup func(r *rig)
		want  string
	}{
		{"github owner", func(r *rig) {
			r.githubSignedIn()
			r.exec.ok(ghOwnerCall, "https://avatars.githubusercontent.com/u/1?v=4\n")
		}, "https://avatars.githubusercontent.com/u/1?v=4"},
		{"gitlab namespace", func(r *rig) {
			r.gitlabSignedIn()
			r.exec.ok("glab api projects/:id --jq .namespace.avatar_url", "https://gitlab.com/a.png\n")
		}, "https://gitlab.com/a.png"},
		{"lookup failure", func(r *rig) { r.githubSignedIn(); r.exec.exit(ghOwnerCall, "boom") }, ""},
		{"unparsable remote", func(r *rig) {
			r.exec.ok(remoteCall, "github.com")
			r.exec.ok(ghAuthCall, "")
		}, ""},
		{"signed out", func(r *rig) { r.exec.ok(remoteCall, githubURL); r.exec.exit(ghAuthCall, "") }, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			tc.setup(r)
			requireEqual(t, r.forge.OwnerAvatarURL(repo), tc.want)
		})
	}
}
