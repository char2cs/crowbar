package decorate_test

import (
	"testing"

	decoratecheckout "github.com/char2cs/crowbar/extensions/git/internal/decorate/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
)

func text(value string) *string {
	return &value
}

func routeChip(
	route string,
	icon *string,
) decoration.Decoration {
	return decoration.Decoration{Chip: &decoration.Chip{
		Icon:     icon,
		Segments: []view.Segment{{Text: route, Tone: "neutral"}},
		Tooltip:  text(route),
	}}
}

func reviewChip(
	icon string,
	segments ...view.Segment,
) decoration.Decoration {
	return decoration.Decoration{Chip: &decoration.Chip{
		Icon:     text(icon),
		Segments: segments,
		Tooltip:  text("Review changes"),
		Action:   text("git.openReview"),
	}}
}

type routeCase struct {
	name  string
	place decoratecheckout.Place
	want  decoration.Decoration
}

func (tc routeCase) run(t *testing.T) {
	r := newRig(t)
	c := checkout()
	c.Place = tc.place
	requireNoError(t, r.service.Chips(c, []string{"t1"}))
	requireEqual(t, r.chips("t1"), []decoration.Decoration{tc.want})
}

func TestChipsShowTheBranchRoute(t *testing.T) {
	cases := []routeCase{
		{
			name:  "repo parent and branch",
			place: decoratecheckout.Place{Repo: "crowbar", Parent: "main", Branch: "feat"},
			want:  routeChip("crowbar/main/feat", nil),
		},
		{
			name:  "parent left out when absent",
			place: decoratecheckout.Place{Repo: "crowbar", Branch: "feat"},
			want:  routeChip("crowbar/feat", nil),
		},
		{
			name:  "parent left out when equal to the branch",
			place: decoratecheckout.Place{Repo: "crowbar", Parent: "feat", Branch: "feat"},
			want:  routeChip("crowbar/feat", nil),
		},
		{
			name:  "repo lead as the icon",
			place: decoratecheckout.Place{Repo: "crowbar", RepoIcon: "star", Branch: "feat"},
			want:  routeChip("crowbar/feat", text("star")),
		},
		{
			name:  "unnamed repo",
			place: decoratecheckout.Place{Branch: "feat"},
			want:  routeChip("feat", nil),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type reviewCase struct {
	name    string
	added   int
	deleted int
	pull    decoratecheckout.Pull
	want    []decoration.Decoration
}

func (tc reviewCase) run(t *testing.T) {
	r := newRig(t)
	c := checkout()
	c.Place = decoratecheckout.Place{Repo: "crowbar", Branch: "feat"}
	c.Added, c.Deleted, c.Pull = tc.added, tc.deleted, tc.pull
	requireNoError(t, r.service.Chips(c, []string{"t1"}))
	requireEqual(t, r.chips("t1"), tc.want)
}

func TestChipsAddTheReviewChipOnlyWithChangesOrAPullRequest(t *testing.T) {
	route := routeChip("crowbar/feat", nil)
	cases := []reviewCase{
		{name: "clean branch", want: []decoration.Decoration{route}},
		{
			name:  "added only",
			added: 5,
			want: []decoration.Decoration{
				route,
				reviewChip("git-pull-request", view.Segment{Text: "+5", Tone: "positive"}),
			},
		},
		{
			name:    "both counts",
			added:   5,
			deleted: 2,
			want: []decoration.Decoration{
				route,
				reviewChip("git-pull-request", view.Segment{Text: "+5", Tone: "positive"}, view.Segment{Text: "-2", Tone: "negative"}),
			},
		},
		{
			name:  "large counts are abbreviated",
			added: 1499,
			want: []decoration.Decoration{
				route,
				reviewChip("git-pull-request", view.Segment{Text: "+1k", Tone: "positive"}),
			},
		},
		{
			name: "a pull request alone",
			pull: decoratecheckout.PullOpen,
			want: []decoration.Decoration{route, reviewChip("git-pull-request")},
		},
		{
			name:  "merged icon",
			pull:  decoratecheckout.PullMerged,
			added: 1,
			want: []decoration.Decoration{
				route,
				reviewChip("git-merge", view.Segment{Text: "+1", Tone: "positive"}),
			},
		},
		{
			name: "closed icon",
			pull: decoratecheckout.PullClosed,
			want: []decoration.Decoration{route, reviewChip("git-fork")},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestChipsAreClearedWhenTheCheckoutHasNoBranch(t *testing.T) {
	r := newRig(t)
	c := checkout()
	c.Place = decoratecheckout.Place{Repo: "crowbar", Branch: "feat"}
	requireNoError(t, r.service.Chips(c, []string{"t1"}))
	c.Place.Branch = ""
	requireNoError(t, r.service.Chips(c, []string{"t1"}))
	requireEqual(t, len(r.chips("t1")), 0)
}

func TestReleaseClearsAThreadsChips(t *testing.T) {
	r := newRig(t)
	c := checkout()
	c.Place = decoratecheckout.Place{Repo: "crowbar", Branch: "feat"}
	requireNoError(t, r.service.Chips(c, []string{"t1", "t2"}))
	requireNoError(t, r.service.Release("t1"))
	requireEqual(t, len(r.chips("t1")), 0)
	requireEqual(t, len(r.chips("t2")), 1)
}

func TestChipsReportEveryFailedThread(t *testing.T) {
	r := newRig(t)
	r.host.Faults.Inject(fault.CallDecorationsSet, fault.NewError(fault.KindFailed, "boom"), 1)
	c := checkout()
	c.Place = decoratecheckout.Place{Repo: "crowbar", Branch: "feat"}
	if err := r.service.Chips(c, []string{"t1", "t2"}); err == nil {
		t.Fatal("expected the failed thread to be reported")
	}
	requireEqual(t, len(r.chips("t1")), 0)
	requireEqual(t, len(r.chips("t2")), 1)
}
