package forge_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/avatar"
	"github.com/char2cs/crowbar/extensions/git/internal/forge/pull"
	wireforge "github.com/char2cs/crowbar/extensions/git/internal/wire/forge"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/clock"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/net"
)

const (
	repo       = "/repo"
	githubURL  = "https://github.com/acme/app.git"
	remoteCall = "git remote get-url origin"
	ghAuthCall = "gh auth status"
	ghBranches = "gh api repos/acme/app/branches --paginate --jq .[] | select(.protected) | .name"
	ghOwnerURL = "gh api repos/acme/app --jq .owner.avatar_url"
	ghOpenList = "gh pr list --state open --limit 500 --json number,state,url,title,headRefName,baseRefName"
	ghPRList   = "gh pr list --head feature --json number,state,url,title,baseRefName,headRefOid --state all"
	anaAvatar  = "https://avatars.githubusercontent.com/ana?size=48"
	ownerImage = "https://avatars.githubusercontent.com/u/1?v=4"
)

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

type scriptedRunner struct {
	results  map[string]cli.Result
	failures map[string]error
	requests []cli.Request
}

func newScriptedRunner() *scriptedRunner {
	return &scriptedRunner{results: map[string]cli.Result{}, failures: map[string]error{}}
}

func keyOf(req cli.Request) string {
	return req.Template + " " + strings.Join(req.Args, " ")
}

func (r *scriptedRunner) Run(req cli.Request) (
	result cli.Result,
	err error,
) {
	r.requests = append(r.requests, req)
	key := keyOf(req)
	if failure, failing := r.failures[key]; failing {
		return cli.Result{}, failure
	}
	result, scripted := r.results[key]
	if !scripted {
		return cli.Result{}, errors.New("unscripted request: " + key)
	}
	return result, nil
}

func (r *scriptedRunner) ok(
	key string,
	stdout string,
) {
	r.results[key] = cli.Result{Stdout: stdout}
}

func (r *scriptedRunner) exit(key string) {
	r.results[key] = cli.Result{ExitCode: 1}
}

func (r *scriptedRunner) githubSignedIn() {
	r.ok(remoteCall, githubURL+"\n")
	r.ok(ghAuthCall, "")
	r.ok(ghBranches, "")
}

type netFetcher struct {
	network *net.Net
}

func (f netFetcher) Fetch(req avatar.FetchRequest) (
	resp avatar.FetchResponse,
	err error,
) {
	response, err := f.network.Fetch(net.Request{Method: "GET", URL: req.URL})
	if err != nil {
		return avatar.FetchResponse{}, err
	}
	return avatar.FetchResponse{Status: int(response.Status), ContentType: "image/png", Body: response.Body}, nil
}

type recordedDebug struct {
	messages []string
}

func (d *recordedDebug) Debug(message string) {
	d.messages = append(d.messages, message)
}

type rig struct {
	*scriptedRunner
	network *net.Net
	debug   *recordedDebug
	forge   *wireforge.Instance
}

func newRig() *rig {
	runner := newScriptedRunner()
	network := net.NewNet(fault.NewFaults())
	debug := &recordedDebug{}
	instance := wireforge.New(wireforge.Deps{
		Exec:    runner,
		Clock:   clock.New(time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)),
		Debug:   debug,
		Fetcher: netFetcher{network: network},
	})
	return &rig{scriptedRunner: runner, network: network, debug: debug, forge: instance}
}

func (r *rig) image(
	url string,
	body string,
) {
	r.network.Respond("GET", url, net.Response{Status: 200, Body: []byte(body)})
}

func TestProtectedBranchesView(t *testing.T) {
	cases := []struct {
		name  string
		setup func(r *rig)
		want  []string
	}{
		{"forge protects branches", func(r *rig) { r.githubSignedIn(); r.ok(ghBranches, "release\nmain\n") }, []string{"release", "main"}},
		{"signed out forge uses the defaults", func(r *rig) { r.ok(remoteCall, githubURL); r.exit(ghAuthCall) }, []string{"main", "develop", "master"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			tc.setup(r)
			requireEqual(t, r.forge.BranchImport().ProtectedBranches(repo), tc.want)
		})
	}
}

func TestRepoImportViewSharesTheForgeInstance(t *testing.T) {
	r := newRig()
	r.githubSignedIn()
	r.ok(ghBranches, "release\n")
	requireEqual(t, r.forge.RepoImport().ProtectedBranches(repo), []string{"release"})
	requireEqual(t, r.forge.BranchImport().ProtectedBranches(repo), []string{"release"})
	requireEqual(t, len(r.requests), 3)
}

func TestOpenPullRequestsView(t *testing.T) {
	r := newRig()
	r.githubSignedIn()
	r.ok(ghOpenList, `[{"number":2,"state":"OPEN","url":"u2","title":"Two","headRefName":"b","baseRefName":"a"}]`)
	requireEqual(t, r.forge.BranchImport().OpenPullRequests(repo), []pull.PRLink{
		{Head: "b", Base: "a", Number: 2, Status: "open", URL: "u2", Title: "Two"},
	})
}

func TestReviewAvatarsView(t *testing.T) {
	cases := []struct {
		name    string
		login   string
		want    string
		wantErr bool
	}{
		{"login picture", "ana", "data:image/png;base64,aW1n", false},
		{"empty login", "", "", true},
		{"unrouted login", "bob", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.image(anaAvatar, "img")
			got, err := r.forge.ReviewAvatars().DataURL(tc.login)
			requireEqual(t, err != nil, tc.wantErr)
			requireEqual(t, got, tc.want)
		})
	}
}

func TestPullsViewSharesTheForgeInstance(t *testing.T) {
	r := newRig()
	r.githubSignedIn()
	r.ok(ghBranches, "release\n")
	r.ok(ghPRList, `[{"number":3,"state":"MERGED","baseRefName":"main"}]`)
	state, err := r.forge.Pulls().PollOnView(repo, "feature")
	requireEqual(t, err, nil)
	requireEqual(t, state.PR != nil && state.PR.Status == "merged", true)
	requireEqual(t, r.forge.RepoImport().ProtectedBranches(repo), []string{"release"})
	requireEqual(t, len(r.requests), 4)
}

func TestIdentitiesViewReadsTheSignedInUser(t *testing.T) {
	r := newRig()
	r.ok("gh api user", `{"login":"ana","name":"Ana"}`)
	r.image(anaAvatar, "img")
	identity := r.forge.Identities().Current(repo)
	requireEqual(t, identity.Login, "ana")
}

func TestTheInstanceHandsOutItsProgramRunner(t *testing.T) {
	if wireforge.New(wireforge.Deps{}).Exec() == nil {
		t.Fatal("no program runner")
	}
}
