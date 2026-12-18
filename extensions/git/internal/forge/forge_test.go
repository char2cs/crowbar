package forge_test

import (
	"errors"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/forge"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/avatar"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/check"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/identity"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/kind"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/run"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/tile"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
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
	replies map[string]run.Output
	errs    map[string]error
	calls   []run.Call
}

func newScriptedExec() *scriptedExec {
	return &scriptedExec{replies: map[string]run.Output{}, errs: map[string]error{}}
}

func keyOf(call run.Call) string {
	return call.Tool + " " + strings.Join(call.Args, " ")
}

func (s *scriptedExec) Run(call run.Call) (
	out run.Output,
	err error,
) {
	s.calls = append(s.calls, call)
	key := keyOf(call)
	if failure, failing := s.errs[key]; failing {
		return run.Output{}, failure
	}
	reply, scripted := s.replies[key]
	if !scripted {
		return run.Output{}, errors.New("unscripted call: " + key)
	}
	return reply, nil
}

func (s *scriptedExec) ok(
	key string,
	stdout string,
) {
	s.replies[key] = run.Output{Stdout: stdout}
}

func (s *scriptedExec) exit(
	key string,
	stderr string,
) {
	s.replies[key] = run.Output{Stderr: stderr, ExitCode: 1}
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
		want  kind.Capability
	}{
		{"github signed in", func(r *rig) { r.githubSignedIn() }, kind.Capability{Kind: kind.KindGitHub, Enabled: true}},
		{"gitlab signed in", func(r *rig) { r.gitlabSignedIn() }, kind.Capability{Kind: kind.KindGitLab, Enabled: true}},
		{"github signed out", func(r *rig) {
			r.exec.ok(remoteCall, githubURL)
			r.exec.exit(ghAuthCall, "not logged in")
		}, kind.Capability{Kind: kind.KindGitHub}},
		{"gh missing", func(r *rig) {
			r.exec.ok(remoteCall, githubURL)
			r.exec.missing(ghAuthCall)
		}, kind.Capability{Kind: kind.KindGitHub}},
		{"unknown host", func(r *rig) { r.exec.ok(remoteCall, "https://bitbucket.org/a/b") }, kind.Capability{Kind: kind.KindNone}},
		{"no origin", func(r *rig) { r.exec.exit(remoteCall, "no such remote") }, kind.Capability{Kind: kind.KindNone}},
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
		want      pull.State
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
			want: pull.State{Protected: true, PR: &pull.PRInfo{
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
			want:      pull.State{Protected: true},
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
			want:   pull.State{},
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
		want  []pull.PRLink
	}{
		{
			name: "github",
			setup: func(r *rig) {
				r.githubSignedIn()
				r.exec.ok(ghOpenList, `[{"number":2,"state":"OPEN","url":"u2","title":"Two","headRefName":"b","baseRefName":"a"}]`)
			},
			want: []pull.PRLink{{Head: "b", Base: "a", Number: 2, Status: "open", URL: "u2", Title: "Two"}},
		},
		{
			name: "gitlab",
			setup: func(r *rig) {
				r.gitlabSignedIn()
				r.exec.ok(glabOpen, `[{"iid":7,"state":"opened","web_url":"u7","title":"Seven","source_branch":"x","target_branch":"y"}]`)
			},
			want: []pull.PRLink{{Head: "x", Base: "y", Number: 7, Status: "open", URL: "u7", Title: "Seven"}},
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

func TestDetectionIsCachedPerPath(t *testing.T) {
	cases := []struct {
		name      string
		setup     func(r *rig)
		elapsed   time.Duration
		wantProbe int
	}{
		{"enabled stays for five minutes", func(r *rig) { r.githubSignedIn() }, 5*time.Minute - time.Second, 1},
		{"enabled expires after five minutes", func(r *rig) { r.githubSignedIn() }, 5 * time.Minute, 2},
		{"miss stays for a minute", func(r *rig) { r.exec.ok(remoteCall, githubURL); r.exec.exit(ghAuthCall, "") }, time.Minute - time.Second, 1},
		{"miss expires after a minute", func(r *rig) { r.exec.ok(remoteCall, githubURL); r.exec.exit(ghAuthCall, "") }, time.Minute, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			tc.setup(r)
			r.forge.Capability(repo)
			r.clock.advance(tc.elapsed)
			r.forge.Capability(repo)
			requireEqual(t, r.exec.count(remoteCall), tc.wantProbe)
		})
	}
}

func TestProtectedBranches(t *testing.T) {
	defaults := []string{"main", "develop", "master"}
	cases := []struct {
		name  string
		setup func(r *rig)
		want  []string
	}{
		{"github list", func(r *rig) { r.githubSignedIn(); r.exec.ok(ghBranches, "main\n\n  release \n") }, []string{"main", "release"}},
		{"gitlab list", func(r *rig) { r.gitlabSignedIn(); r.exec.ok(glabBranch, "trunk\n") }, []string{"trunk"}},
		{"empty list is not a fallback", func(r *rig) { r.githubSignedIn(); r.exec.ok(ghBranches, "") }, nil},
		{"lookup failure", func(r *rig) { r.githubSignedIn(); r.exec.exit(ghBranches, "boom") }, defaults},
		{"no forge", func(r *rig) { r.exec.exit(remoteCall, "") }, defaults},
		{"signed out", func(r *rig) { r.exec.ok(remoteCall, githubURL); r.exec.exit(ghAuthCall, "") }, defaults},
		{"unparsable remote", func(r *rig) { r.exec.ok(remoteCall, "github.com"); r.exec.ok(ghAuthCall, "") }, defaults},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			tc.setup(r)
			requireEqual(t, r.forge.ProtectedBranches(repo), tc.want)
		})
	}
}

func TestProtectedBranchesAreCachedForFiveMinutes(t *testing.T) {
	cases := []struct {
		name      string
		elapsed   time.Duration
		wantReads int
	}{
		{"within the window", 5*time.Minute - time.Second, 1},
		{"after the window", 5 * time.Minute, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.githubSignedIn()
			r.exec.ok(ghBranches, "main")
			r.forge.ProtectedBranches(repo)
			r.clock.advance(tc.elapsed)
			r.forge.ProtectedBranches(repo)
			requireEqual(t, r.exec.count(ghBranches), tc.wantReads)
		})
	}
}

func TestProtectedFailuresAreNotCached(t *testing.T) {
	r := newRig()
	r.githubSignedIn()
	r.exec.exit(ghBranches, "boom")
	r.forge.ProtectedBranches(repo)
	r.exec.ok(ghBranches, "main")
	requireEqual(t, r.forge.ProtectedBranches(repo), []string{"main"})
}

func TestProtectedCacheIsSharedByRemote(t *testing.T) {
	r := newRig()
	r.githubSignedIn()
	r.exec.ok(ghBranches, "main")
	r.forge.ProtectedBranches("/repo/one")
	r.forge.ProtectedBranches("/repo/two")
	requireEqual(t, r.exec.count(ghBranches), 1)
}

func TestAvatarErrorMessages(t *testing.T) {
	cause := errors.New("denied")
	cases := []struct {
		name string
		err  *avatar.AvatarError
		want string
	}{
		{"with cause", &avatar.AvatarError{URL: "u", Reason: "fetch failed", Err: cause}, "avatar: fetch failed: u: denied"},
		{"without cause", &avatar.AvatarError{URL: "u", Reason: "image too large"}, "avatar: image too large: u"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireEqual(t, tc.err.Error(), tc.want)
		})
	}
	requireEqual(t, errors.Is(&avatar.AvatarError{Err: cause}, cause), true)
}

const (
	anaURL      = "https://avatars.githubusercontent.com/ana?size=48"
	imageBase64 = "data:image/png;base64,aW1n"
)

type scriptedFetcher struct {
	responses map[string]avatar.FetchResponse
	failures  map[string]error
	requests  []avatar.FetchRequest
}

func newScriptedFetcher() *scriptedFetcher {
	return &scriptedFetcher{responses: map[string]avatar.FetchResponse{}, failures: map[string]error{}}
}

func (f *scriptedFetcher) Fetch(req avatar.FetchRequest) (
	resp avatar.FetchResponse,
	err error,
) {
	f.requests = append(f.requests, req)
	if failure, failing := f.failures[req.URL]; failing {
		return avatar.FetchResponse{}, failure
	}
	resp, scripted := f.responses[req.URL]
	if !scripted {
		return avatar.FetchResponse{}, errors.New("unscripted fetch: " + req.URL)
	}
	return resp, nil
}

func (f *scriptedFetcher) image(url string) {
	f.responses[url] = avatar.FetchResponse{Status: 200, ContentType: "image/png", Body: []byte("img")}
}

func TestAvatarDataURLFrom(t *testing.T) {
	cases := []struct {
		name       string
		setup      func(f *scriptedFetcher)
		want       string
		wantReason string
	}{
		{"image", func(f *scriptedFetcher) { f.image(anaURL) }, imageBase64, ""},
		{"missing content type defaults to png", func(f *scriptedFetcher) {
			f.responses[anaURL] = avatar.FetchResponse{Status: 200, Body: []byte("img")}
		}, imageBase64, ""},
		{"other content type is kept", func(f *scriptedFetcher) {
			f.responses[anaURL] = avatar.FetchResponse{Status: 200, ContentType: "image/svg+xml", Body: []byte("img")}
		}, "data:image/svg+xml;base64,aW1n", ""},
		{"not found", func(f *scriptedFetcher) { f.responses[anaURL] = avatar.FetchResponse{Status: 404} }, "", "unexpected status"},
		{"too large", func(f *scriptedFetcher) {
			f.responses[anaURL] = avatar.FetchResponse{Status: 200, Body: []byte(strings.Repeat("x", 2<<20+1))}
		}, "", "image too large"},
		{"transport failure", func(f *scriptedFetcher) { f.failures[anaURL] = errors.New("denied") }, "", "fetch failed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fetcher := newScriptedFetcher()
			tc.setup(fetcher)
			got, err := avatar.NewAvatars(fetcher).DataURLFrom(anaURL)
			requireEqual(t, got, tc.want)
			requireEqual(t, avatarReason(err), tc.wantReason)
			requireEqual(t, fetcher.requests, []avatar.FetchRequest{{URL: anaURL, Timeout: 10 * time.Second}})
		})
	}
}

func avatarReason(err error) string {
	var failure *avatar.AvatarError
	if !errors.As(err, &failure) {
		return ""
	}
	return failure.Reason
}

func TestAvatarDataURLForLogin(t *testing.T) {
	cases := []struct {
		name         string
		login        string
		wantRequests []string
		wantReason   string
	}{
		{"plain login", "ana", []string{anaURL}, ""},
		{"escaped login", "a b/c", []string{"https://avatars.githubusercontent.com/a%20b%2Fc?size=48"}, ""},
		{"empty login", "", nil, "no avatar source"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fetcher := fetcherWithImages(tc.wantRequests)
			_, err := avatar.NewAvatars(fetcher).DataURL(tc.login)
			requireEqual(t, avatarReason(err), tc.wantReason)
			requireEqual(t, requestedURLs(fetcher), tc.wantRequests)
		})
	}
}

func fetcherWithImages(urls []string) *scriptedFetcher {
	fetcher := newScriptedFetcher()
	for _, url := range urls {
		fetcher.image(url)
	}
	return fetcher
}

func requestedURLs(fetcher *scriptedFetcher) (urls []string) {
	for _, req := range fetcher.requests {
		urls = append(urls, req.URL)
	}
	return urls
}

func TestAvatarDataURLFromEmptySource(t *testing.T) {
	fetcher := newScriptedFetcher()
	_, err := avatar.NewAvatars(fetcher).DataURLFrom("")
	requireEqual(t, avatarReason(err), "no avatar source")
	requireEqual(t, len(fetcher.requests), 0)
}

func TestAvatarAtTheSizeLimitIsAccepted(t *testing.T) {
	fetcher := newScriptedFetcher()
	fetcher.responses[anaURL] = avatar.FetchResponse{Status: 200, Body: []byte(strings.Repeat("x", 2<<20))}
	got, err := avatar.NewAvatars(fetcher).DataURLFrom(anaURL)
	requireNoError(t, err)
	requireEqual(t, strings.HasPrefix(got, "data:image/png;base64,"), true)
}

type recordedStatus struct {
	published [][]check.StatusLine
}

func (s *recordedStatus) Status(lines []check.StatusLine) {
	s.published = append(s.published, lines)
}

func TestCheckerProbesEachToolWithAShortDeadline(t *testing.T) {
	exec := newScriptedExec()
	exec.ok("git --version", "git version 2.45.1\n")
	exec.ok("gh --version", "")
	exec.exit("gh auth status", "")
	exec.missing("glab --version")
	sink := &recordedStatus{}
	check.NewChecker(exec, sink).Publish(repo)
	var keys []string
	for _, call := range exec.calls {
		keys = append(keys, keyOf(call))
		requireEqual(t, call.Timeout, 5*time.Second)
		requireEqual(t, call.Cwd, repo)
	}
	requireEqual(t, keys, []string{"git --version", "gh --version", "gh auth status", "glab --version"})
	requireEqual(t, len(sink.published), 1)
}

func TestCLIErrorMessage(t *testing.T) {
	cause := errors.New("spawn")
	cases := []struct {
		name string
		err  *fault.CLIError
		want string
	}{
		{"exit", &fault.CLIError{Tool: "gh", Verb: "pr", Stderr: "bad", Err: &fault.ExitError{Code: 1}}, `gh pr: stderr="bad": exit status 1`},
		{"spawn", &fault.CLIError{Tool: "glab", Verb: "mr", Err: cause}, `glab mr: stderr="": spawn`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireEqual(t, tc.err.Error(), tc.want)
			requireEqual(t, tc.err.Detail(), tc.err.Stderr)
		})
	}
	requireEqual(t, errors.Is(&fault.CLIError{Err: cause}, cause), true)
}

func TestCLIFailuresCarryToolVerbAndStderr(t *testing.T) {
	cases := []struct {
		name       string
		setup      func(r *rig)
		wantStderr string
		wantExit   *fault.ExitError
	}{
		{"non zero exit", func(r *rig) {
			r.exec.replies[ghBranches] = run.Output{Stderr: "  HTTP 404 \n", ExitCode: 4}
		}, "HTTP 404", &fault.ExitError{Code: 4}},
		{"spawn failure", func(r *rig) { r.exec.missing(ghBranches) }, "", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.githubSignedIn()
			tc.setup(r)
			_, err := r.forge.PollOnView(repo, "feature")
			var failure *fault.CLIError
			requireEqual(t, errors.As(err, &failure), true)
			requireEqual(t, failure.Tool, "gh")
			requireEqual(t, failure.Verb, "api")
			requireEqual(t, failure.Detail(), tc.wantStderr)
			requireEqual(t, exitOf(err), tc.wantExit)
		})
	}
}

func exitOf(err error) (exit *fault.ExitError) {
	if !errors.As(err, &exit) {
		return nil
	}
	return exit
}

func TestCLICallsCarryTheWorkingDirectoryAndDeadline(t *testing.T) {
	r := newRig()
	r.githubSignedIn()
	r.exec.ok(ghBranches, "main")
	r.forge.ProtectedBranches(repo)
	for _, call := range r.exec.calls {
		requireEqual(t, call.Cwd, repo)
		requireEqual(t, call.Timeout, 30*time.Second)
	}
}

func TestInvalidJSONIsReportedNotFatal(t *testing.T) {
	r := newRig()
	r.githubSignedIn()
	r.exec.ok(ghBranches, "main")
	r.exec.ok(ghPRList, "<html>")
	state, err := r.forge.PollOnView(repo, "feature")
	requireNoError(t, err)
	requireEqual(t, state.PR == nil, true)
	requireEqual(t, len(r.debug.messages), 1)
	requireEqual(t, strings.Contains(r.debug.messages[0], "parse: unmarshal"), true)
}

func TestExitErrorMessage(t *testing.T) {
	cases := []struct {
		code int
		want string
	}{
		{1, "exit status 1"},
		{128, "exit status 128"},
	}
	for _, tc := range cases {
		requireEqual(t, (&fault.ExitError{Code: tc.code}).Error(), tc.want)
	}
}

func TestGitHubStatesMapToThreeStatuses(t *testing.T) {
	cases := []struct {
		state string
		want  string
	}{
		{"OPEN", "open"},
		{"open", "open"},
		{"MERGED", "merged"},
		{"CLOSED", "closed"},
		{"", "closed"},
	}
	for _, tc := range cases {
		t.Run(tc.state, func(t *testing.T) {
			r := newRig()
			r.githubSignedIn()
			r.exec.ok(ghOpenList, `[{"number":1,"state":"`+tc.state+`"}]`)
			requireEqual(t, r.forge.OpenPullRequests(repo), []pull.PRLink{{Number: 1, Status: tc.want}})
		})
	}
}

func TestGitLabStatesMapToThreeStatuses(t *testing.T) {
	cases := []struct {
		state string
		want  string
	}{
		{"opened", "open"},
		{"OPENED", "open"},
		{"merged", "merged"},
		{"closed", "closed"},
		{"locked", "closed"},
	}
	for _, tc := range cases {
		t.Run(tc.state, func(t *testing.T) {
			r := newRig()
			r.gitlabSignedIn()
			r.exec.ok(glabOpen, `[{"iid":1,"state":"`+tc.state+`"}]`)
			requireEqual(t, r.forge.OpenPullRequests(repo), []pull.PRLink{{Number: 1, Status: tc.want}})
		})
	}
}

func TestGitLabMergeRequestsNeedNoSlug(t *testing.T) {
	r := newRig()
	r.exec.ok(remoteCall, "https://gitlab.com")
	r.exec.ok(glabAuth, "")
	r.exec.ok(glabBranch, "trunk")
	requireEqual(t, r.forge.ProtectedBranches(repo), []string{"trunk"})
}

const (
	ghUserCall   = "gh api user"
	configName   = "git config user.name"
	configEmail  = "git config user.email"
	profileURL   = "https://avatars.githubusercontent.com/u/1?v=4"
	profileLogin = "https://avatars.githubusercontent.com/ana?size=48"
)

type identityRig struct {
	exec    *scriptedExec
	fetcher *scriptedFetcher
}

func TestCurrentIdentity(t *testing.T) {
	cases := []struct {
		name  string
		setup func(r *identityRig)
		want  identity.Identity
	}{
		{
			name: "gh user with avatar url",
			setup: func(r *identityRig) {
				r.exec.ok(ghUserCall, `{"login":" ana ","name":" Ana B ","avatar_url":"`+profileURL+`"}`)
				r.fetcher.image(profileURL)
			},
			want: identity.Identity{Login: "ana", DisplayName: "Ana B", AvatarURL: imageBase64},
		},
		{
			name: "gh user without avatar url falls back to the login picture",
			setup: func(r *identityRig) {
				r.exec.ok(ghUserCall, `{"login":"ana","name":"Ana"}`)
				r.fetcher.image(profileLogin)
			},
			want: identity.Identity{Login: "ana", DisplayName: "Ana", AvatarURL: imageBase64},
		},
		{
			name: "avatar fetch failure leaves the avatar empty",
			setup: func(r *identityRig) {
				r.exec.ok(ghUserCall, `{"login":"ana","avatar_url":"`+profileURL+`"}`)
				r.fetcher.failures[profileURL] = errors.New("denied")
			},
			want: identity.Identity{Login: "ana"},
		},
		{
			name:  "gh user without login or avatar",
			setup: func(r *identityRig) { r.exec.ok(ghUserCall, `{"name":"Ana"}`) },
			want:  identity.Identity{DisplayName: "Ana"},
		},
		{
			name: "gh signed out falls back to git config",
			setup: func(r *identityRig) {
				r.exec.exit(ghUserCall, "auth")
				r.exec.ok(configName, "Ana Config\n")
				r.exec.ok(configEmail, "ana@example.org\n")
			},
			want: identity.Identity{DisplayName: "Ana Config", Email: "ana@example.org"},
		},
		{
			name: "gh missing falls back to git config",
			setup: func(r *identityRig) {
				r.exec.missing(ghUserCall)
				r.exec.ok(configName, "Ana")
				r.exec.exit(configEmail, "")
			},
			want: identity.Identity{DisplayName: "Ana"},
		},
		{
			name: "invalid gh json falls back to git config",
			setup: func(r *identityRig) {
				r.exec.ok(ghUserCall, "oops")
				r.exec.ok(configName, "Ana")
				r.exec.ok(configEmail, "a@b")
			},
			want: identity.Identity{DisplayName: "Ana", Email: "a@b"},
		},
		{
			name: "nothing known",
			setup: func(r *identityRig) {
				r.exec.exit(ghUserCall, "")
				r.exec.exit(configName, "")
				r.exec.exit(configEmail, "")
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := &identityRig{exec: newScriptedExec(), fetcher: newScriptedFetcher()}
			tc.setup(r)
			identities := identity.NewIdentities(r.exec, avatar.NewAvatars(r.fetcher))
			requireEqual(t, identities.Current(repo), tc.want)
		})
	}
}

func TestIdentityAction(t *testing.T) {
	cases := []struct {
		name  string
		cwd   string
		setup func(r *identityRig)
		want  string
		kind  guest.ErrorKind
	}{
		{
			name: "gh user as the ui reads it",
			cwd:  repo,
			setup: func(r *identityRig) {
				r.exec.ok(ghUserCall, `{"login":"octocat","name":"The Octocat","avatar_url":"`+profileURL+`"}`)
				r.fetcher.image(profileURL)
			},
			want: `{"login":"octocat","displayName":"The Octocat","email":"","avatarUrl":"` + imageBase64 + `"}`,
		},
		{
			name: "git config fallback",
			cwd:  repo,
			setup: func(r *identityRig) {
				r.exec.exit(ghUserCall, "auth")
				r.exec.ok(configName, "Ana")
				r.exec.ok(configEmail, "a@b")
			},
			want: `{"login":"","displayName":"Ana","email":"a@b","avatarUrl":""}`,
		},
		{name: "no folder", setup: func(*identityRig) {}, kind: guest.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runIdentityAction(t, tc.cwd, tc.setup, tc.want, tc.kind)
		})
	}
}

func runIdentityAction(
	t *testing.T,
	cwd string,
	setup func(r *identityRig),
	want string,
	kind guest.ErrorKind,
) {
	r := &identityRig{exec: newScriptedExec(), fetcher: newScriptedFetcher()}
	setup(r)
	identities := identity.NewIdentities(r.exec, avatar.NewAvatars(r.fetcher))
	result, err := identities.Actions()[identity.ActionIdentity](guest.Call{CWD: cwd}, `{"workspace":"w1"}`)
	if kind != "" {
		var failure guest.Error
		if !errors.As(err, &failure) || failure.Kind != kind {
			t.Fatalf("error = %v, want kind %s", err, kind)
		}
		return
	}
	if err != nil || result.Value != want {
		t.Fatalf("value = %s (%v), want %s", result.Value, err, want)
	}
}

func TestKindOf(t *testing.T) {
	cases := []struct {
		name   string
		remote string
		want   kind.Kind
	}{
		{"github https", "https://github.com/acme/app.git", kind.KindGitHub},
		{"github ssh", "git@github.com:acme/app.git", kind.KindGitHub},
		{"github uppercase", "https://GitHub.com/acme/app", kind.KindGitHub},
		{"gitlab.com", "https://gitlab.com/acme/app.git", kind.KindGitLab},
		{"self hosted gitlab", "git@gitlab.example.org:acme/app.git", kind.KindGitLab},
		{"other host", "https://bitbucket.org/acme/app.git", kind.KindNone},
		{"empty", "", kind.KindNone},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireEqual(t, kind.KindOf(tc.remote), tc.want)
		})
	}
}

func TestKindDecidesWhichCLIChecksSignIn(t *testing.T) {
	cases := []struct {
		name     string
		remote   string
		wantAuth string
	}{
		{"github", githubURL, ghAuthCall},
		{"gitlab", gitlabURL, glabAuth},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.exec.ok(remoteCall, tc.remote)
			r.exec.ok(tc.wantAuth, "")
			requireEqual(t, r.forge.Capability(repo).Enabled, true)
			requireEqual(t, r.exec.count(tc.wantAuth), 1)
		})
	}
}

func TestProtectedLinesAreTrimmedAndBlanksDropped(t *testing.T) {
	cases := []struct {
		name string
		out  string
		want []string
	}{
		{"padding and blanks", "main\n\n  release \r\n\t\ndev", []string{"main", "release", "dev"}},
		{"only blanks", "\n \n", nil},
		{"single", "main", []string{"main"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.githubSignedIn()
			r.exec.ok(ghBranches, tc.out)
			requireEqual(t, r.forge.ProtectedBranches(repo), tc.want)
		})
	}
}

func TestPullRequestRanking(t *testing.T) {
	cases := []struct {
		name  string
		setup func(r *rig)
		want  *pull.PRInfo
	}{
		{
			name: "open beats a newer merged one",
			setup: func(r *rig) {
				r.githubSignedIn()
				r.exec.ok(ghPRList, `[{"number":9,"state":"MERGED","url":"u9","title":"t9","baseRefName":"main"},{"number":3,"state":"OPEN","url":"u3","title":"t3","baseRefName":"dev"}]`)
			},
			want: &pull.PRInfo{Number: 3, Status: "open", URL: "u3", Title: "t3", TargetBranch: "dev"},
		},
		{
			name: "newer open wins over older open",
			setup: func(r *rig) {
				r.githubSignedIn()
				r.exec.ok(ghPRList, `[{"number":3,"state":"OPEN","baseRefName":"a"},{"number":8,"state":"open","baseRefName":"b"},{"number":5,"state":"OPEN","baseRefName":"c"}]`)
			},
			want: &pull.PRInfo{Number: 8, Status: "open", TargetBranch: "b"},
		},
		{
			name: "newer closed wins over older closed",
			setup: func(r *rig) {
				r.githubSignedIn()
				r.exec.ok(ghPRList, `[{"number":8,"state":"CLOSED","baseRefName":"b"},{"number":2,"state":"CLOSED","baseRefName":"a"}]`)
			},
			want: &pull.PRInfo{Number: 8, Status: "closed", TargetBranch: "b"},
		},
		{
			name: "gitlab opened beats merged",
			setup: func(r *rig) {
				r.gitlabSignedIn()
				r.exec.ok(glabPRList, `[{"iid":4,"state":"opened","target_branch":"main"},{"iid":6,"state":"merged","target_branch":"main","sha":"deadbeef"}]`)
			},
			want: &pull.PRInfo{Number: 4, Status: "open", TargetBranch: "main"},
		},
		{
			name: "gitlab fields map to the shared info",
			setup: func(r *rig) {
				r.gitlabSignedIn()
				r.exec.ok(glabPRList, `[{"iid":1,"state":"locked","web_url":"w","title":"T","target_branch":"main"}]`)
			},
			want: &pull.PRInfo{Number: 1, Status: "closed", URL: "w", Title: "T", TargetBranch: "main"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			tc.setup(r)
			state, err := r.forge.PollOnView(repo, "feature")
			requireNoError(t, err)
			requireEqual(t, state.PR, tc.want)
		})
	}
}

const (
	ancestorCall = "git merge-base --is-ancestor deadbeef feature"
	unrelated    = "git merge-base --is-ancestor cafe feature"
)

func TestPullRequestOwnership(t *testing.T) {
	cases := []struct {
		name  string
		setup func(r *rig)
		want  *pull.PRInfo
	}{
		{
			name: "merged pull request containing the branch tip is kept",
			setup: func(r *rig) {
				r.githubSignedIn()
				r.exec.ok(ghPRList, `[{"number":2,"state":"MERGED","headRefOid":"deadbeef","baseRefName":"main"}]`)
				r.exec.ok(ancestorCall, "")
			},
			want: &pull.PRInfo{Number: 2, Status: "merged", TargetBranch: "main"},
		},
		{
			name: "closed pull request from an unrelated tip is dropped",
			setup: func(r *rig) {
				r.githubSignedIn()
				r.exec.ok(ghPRList, `[{"number":2,"state":"CLOSED","headRefOid":"cafe"}]`)
				r.exec.exit(unrelated, "")
			},
		},
		{
			name: "merged without a tip is kept",
			setup: func(r *rig) {
				r.githubSignedIn()
				r.exec.ok(ghPRList, `[{"number":2,"state":"MERGED"}]`)
			},
			want: &pull.PRInfo{Number: 2, Status: "merged"},
		},
		{
			name: "open pull request is kept without asking git",
			setup: func(r *rig) {
				r.githubSignedIn()
				r.exec.ok(ghPRList, `[{"number":2,"state":"OPEN","headRefOid":"cafe"}]`)
			},
			want: &pull.PRInfo{Number: 2, Status: "open"},
		},
		{
			name: "no pull requests",
			setup: func(r *rig) {
				r.githubSignedIn()
				r.exec.ok(ghPRList, `[]`)
			},
		},
		{
			name: "gitlab merge request from an unrelated sha is dropped",
			setup: func(r *rig) {
				r.gitlabSignedIn()
				r.exec.ok(glabPRList, `[{"iid":2,"state":"merged","sha":"cafe"}]`)
				r.exec.exit(unrelated, "")
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			tc.setup(r)
			state, err := r.forge.PollOnView(repo, "feature")
			requireNoError(t, err)
			requireEqual(t, state.PR, tc.want)
		})
	}
}

func TestRemoteFormsResolveTheRepoSlug(t *testing.T) {
	cases := []struct {
		name   string
		remote string
		want   string
	}{
		{"https with suffix", "https://github.com/acme/app.git", "acme/app"},
		{"https without suffix", "https://github.com/acme/app", "acme/app"},
		{"ssh scp form", "git@github.com:acme/app.git", "acme/app"},
		{"ssh url form", "ssh://git@github.com/acme/app.git", "acme/app"},
		{"nested path", "https://github.com/acme/team/app", "acme/team/app"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.exec.ok(remoteCall, tc.remote)
			r.exec.ok(ghAuthCall, "")
			r.exec.ok("gh api repos/"+tc.want+"/branches --paginate --jq .[] | select(.protected) | .name", "special")
			requireEqual(t, r.forge.ProtectedBranches(repo), []string{"special"})
		})
	}
}

func TestRemoteWithoutPathHasNoSlug(t *testing.T) {
	cases := []string{"https://github.com", "github.com/acme/app", "git@github.com"}
	for _, remote := range cases {
		t.Run(remote, func(t *testing.T) {
			r := newRig()
			r.exec.ok(remoteCall, remote)
			r.exec.ok(ghAuthCall, "")
			requireEqual(t, r.forge.OwnerAvatarURL(repo), "")
			requireEqual(t, r.exec.count(ghOwnerCall), 0)
		})
	}
}

func TestStatusLinesUseDevelopsOnboardingStrings(t *testing.T) {
	cases := []struct {
		name  string
		setup func(e *scriptedExec)
		want  []check.StatusLine
	}{
		{
			name: "everything ready",
			setup: func(e *scriptedExec) {
				e.ok("git --version", "git version 2.45.1\n")
				e.ok("gh --version", "")
				e.ok("gh auth status", "")
				e.ok("glab --version", "")
				e.ok("glab auth status", "")
			},
			want: []check.StatusLine{
				{Tone: tile.TonePositive, Text: "2.45.1"},
				{Tone: tile.TonePositive, Text: "Authenticated"},
				{Tone: tile.TonePositive, Text: "Authenticated"},
			},
		},
		{
			name: "git version missing from output",
			setup: func(e *scriptedExec) {
				e.ok("git --version", "")
				e.missing("gh --version")
				e.missing("glab --version")
			},
			want: []check.StatusLine{
				{Tone: tile.TonePositive, Text: "Installed"},
				{Tone: tile.ToneWarning, Text: "Not installed — optional, enables GitHub features"},
				{Tone: tile.ToneWarning, Text: "Not installed — optional, enables GitLab features"},
			},
		},
		{
			name: "git missing and clis signed out",
			setup: func(e *scriptedExec) {
				e.missing("git --version")
				e.ok("gh --version", "")
				e.exit("gh auth status", "")
				e.ok("glab --version", "")
				e.exit("glab auth status", "")
			},
			want: []check.StatusLine{
				{Tone: tile.ToneNegative, Text: "Not found — install from git-scm.com"},
				{Tone: tile.ToneWarning, Text: "Not signed in — run: gh auth login"},
				{Tone: tile.ToneWarning, Text: "Not signed in — run: glab auth login"},
			},
		},
		{
			name: "version probe exiting non zero counts as missing",
			setup: func(e *scriptedExec) {
				e.exit("git --version", "")
				e.exit("gh --version", "")
				e.exit("glab --version", "")
			},
			want: []check.StatusLine{
				{Tone: tile.ToneNegative, Text: "Not found — install from git-scm.com"},
				{Tone: tile.ToneWarning, Text: "Not installed — optional, enables GitHub features"},
				{Tone: tile.ToneWarning, Text: "Not installed — optional, enables GitLab features"},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			exec := newScriptedExec()
			tc.setup(exec)
			sink := &recordedStatus{}
			check.NewChecker(exec, sink).Publish(repo)
			requireEqual(t, sink.published, [][]check.StatusLine{tc.want})
		})
	}
}

func TestTileLabel(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"lowercase letter", "crowbar", "C"},
		{"skips punctuation", "-.rabbyte", "R"},
		{"digit", "9lives", "9"},
		{"unicode letter", "élan", "É"},
		{"nothing usable", "--", "?"},
		{"empty", "", "?"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireEqual(t, tile.TileOf(tc.in).Label, tc.want)
		})
	}
}

func TestTileColor(t *testing.T) {
	palette := []string{
		"avatar-rose", "avatar-amber", "avatar-emerald", "avatar-cyan",
		"avatar-indigo", "avatar-violet", "avatar-slate", "avatar-pink",
	}
	requireEqual(t, tile.TileOf("").Color, "avatar-violet")
	names := []string{"crowbar", "rabbyte", "app", "api", "docs", "web", "core", "tools", "x"}
	seen := map[string]bool{}
	for _, name := range names {
		color := tile.TileOf(name).Color
		requireEqual(t, slices.Contains(palette, color), true)
		requireEqual(t, tile.TileOf(name).Color, color)
		seen[color] = true
	}
	requireEqual(t, len(seen) > 1, true)
}

func TestCacheEvictsExpiredEntriesBeforeResetting(t *testing.T) {
	r := newRig()
	r.githubSignedIn()
	for i := range 200 {
		r.forge.Capability("/old/" + strconv.Itoa(i))
	}
	r.clock.advance(6 * time.Minute)
	for i := range 200 {
		r.forge.Capability("/new/" + strconv.Itoa(i))
	}
	before := r.exec.count(remoteCall)
	r.forge.Capability("/new/0")
	requireEqual(t, r.exec.count(remoteCall), before)
}

func TestCacheResetsWhenFullOfLiveEntries(t *testing.T) {
	r := newRig()
	r.githubSignedIn()
	for i := range 300 {
		r.forge.Capability("/live/" + strconv.Itoa(i))
	}
	before := r.exec.count(remoteCall)
	r.forge.Capability("/live/299")
	requireEqual(t, r.exec.count(remoteCall), before)
	r.forge.Capability("/live/0")
	requireEqual(t, r.exec.count(remoteCall), before+1)
}
