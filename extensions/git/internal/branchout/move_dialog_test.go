package branchout_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

const (
	optionsAction = "git.move-to-branch-options"
	checkAction   = "git.move-to-branch-check"
	moveAction    = "git.move-to-branch"
)

type offer struct {
	name  string
	setup func(r *rig)
	call  func(r *rig) invocation.Call
	want  func(r *rig) string
}

func TestOptionsDescribeWhatTheDialogOffers(t *testing.T) {
	tests := []offer{
		{
			name: "in a repository",
			call: (*rig).call,
			want: func(*rig) string { return `{"inRepository":true,"repositories":[],"changedFiles":0}` },
		},
		{
			name:  "in a repository with uncommitted changes",
			setup: func(r *rig) { r.changes.files = map[string]int{r.repo.Dir(): 3} },
			call:  (*rig).call,
			want:  func(*rig) string { return `{"inRepository":true,"repositories":[],"changedFiles":3}` },
		},
		{
			name: "outside without a repository",
			call: (*rig).outside,
			want: func(*rig) string { return `{"inRepository":false,"repositories":[],"changedFiles":0}` },
		},
		{
			name:  "outside with two repositories",
			setup: (*rig).drawTwoRepositories,
			call:  (*rig).outside,
			want: func(r *rig) string {
				return `{"inRepository":false,"repositories":[{"key":"` + r.repoKey() + `","label":"app"},` +
					`{"key":"repo:/work/web","label":"web"}],"changedFiles":0}`
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireOffered(t, tt)
		})
	}
}

func requireOffered(
	t *testing.T,
	tt offer,
) {
	t.Helper()
	r := newRig(t)
	if tt.setup != nil {
		tt.setup(r)
	}
	requireEqual(t, r.ask(optionsAction, tt.call(r), ""), tt.want(r))
	r.requireNothingQueued()
}

func (r *rig) ask(
	action string,
	call invocation.Call,
	values string,
) string {
	r.t.Helper()
	handler, found := r.service.Actions()[action]
	if !found {
		r.t.Fatalf("no handler for %s", action)
	}
	result, err := handler(call, values)
	if err != nil {
		r.t.Fatalf("%s: %v", action, err)
	}
	return result.Value
}

func TestOptionsReportChangesThatCannotBeCounted(t *testing.T) {
	r := newRig(t)
	r.changes.failure = errors.New("no status")
	if _, err := r.service.Actions()[optionsAction](r.call(), ""); err == nil {
		t.Fatal("options should report the failure")
	}
}

type naming struct {
	name     string
	branches []string
	typed    string
	want     string
}

func TestCheckSaysWhatIsWrongWithAName(t *testing.T) {
	const notAllowed = "Git does not allow this name."
	tests := []naming{
		{name: "empty is generated later"},
		{name: "free", typed: "fix-login"},
		{name: "free with a folder", typed: "team/fix-login"},
		{name: "taken", branches: []string{"feat"}, typed: "feat", want: "A branch named feat already exists."},
		{name: "taken in another case", branches: []string{"FEAT"}, typed: "feat", want: "A branch named feat already exists."},
		{name: "below a branch", branches: []string{"feat"}, typed: "feat/login", want: "A branch named feat already exists."},
		{name: "above a branch", branches: []string{"feat/login"}, typed: "feat", want: "A branch named feat/login already exists."},
		{name: "a space", typed: "fix login", want: notAllowed},
		{name: "an option", typed: "-f", want: notAllowed},
		{name: "the last branch", typed: "@{-1}", want: notAllowed},
		{name: "a lock", typed: "feat.lock", want: notAllowed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireNamed(t, tt)
		})
	}
}

func requireNamed(
	t *testing.T,
	tt naming,
) {
	t.Helper()
	r := newRig(t)
	for _, branch := range tt.branches {
		r.repo.Git("branch", branch)
	}
	requireEqual(t, r.ask(checkAction, r.call(), `{"name":"`+tt.typed+`"}`), `{"problem":"`+tt.want+`"}`)
	r.requireNothingQueued()
}

func TestCheckLooksInTheChosenRepository(t *testing.T) {
	r := newRig(t)
	r.drawTwoRepositories()
	takeBranch(r)
	values := `{"name":"feat","repository":"` + r.repoKey() + `"}`
	requireEqual(t, r.ask(checkAction, r.outside(), values), `{"problem":"A branch named feat already exists."}`)
}

func TestMoveQueuesTheSameCutAsTheTool(t *testing.T) {
	r := newRig(t)
	r.ask(moveAction, r.call(), `{"name":"fix-login"}`)
	r.requireQueued("fix-login")
}

func TestMoveGeneratesANameWhenTheFieldWasEmpty(t *testing.T) {
	r := newRig(t)
	r.ask(moveAction, r.call(), `{"name":""}`)
	r.requireQueued("chat-aaaa1111")
}

func TestMoveFromOutsideUsesTheChosenRepository(t *testing.T) {
	r := newRig(t)
	r.drawTwoRepositories()
	r.ask(moveAction, r.outside(), `{"name":"feat","repository":"`+r.repoKey()+`"}`)
	r.requireQueuedFromOutside("feat")
}

func TestTheDialogNeedsWellFormedValues(t *testing.T) {
	for _, action := range []string{checkAction, moveAction} {
		t.Run(action, func(t *testing.T) {
			r := newRig(t)
			handler, found := r.service.Actions()[action]
			requireEqual(t, found, true)
			_, err := handler(r.call(), `{`)
			requireKind(t, err, problem.KindInvalid)
			r.requireNothingQueued()
		})
	}
}
