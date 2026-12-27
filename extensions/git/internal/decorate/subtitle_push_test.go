package decorate_test

import (
	"testing"

	decoratecheckout "github.com/char2cs/crowbar/extensions/git/internal/decorate/checkout"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/view"
)

type subtitleCase struct {
	name    string
	place   decoratecheckout.Place
	title   string
	added   int
	deleted int
	locked  bool
	want    []view.Segment
}

func (tc subtitleCase) run(t *testing.T) {
	r := newRig(t)
	c := checkout()
	c.Place, c.Title, c.Added, c.Deleted = tc.place, tc.title, tc.added, tc.deleted
	c.Locked = tc.locked
	requireNoError(t, r.service.Refresh(c, nil))
	if tc.want == nil {
		requireEqual(t, len(r.subtitle()), 0)
		return
	}
	requireEqual(t, r.subtitle(), []decoration.Decoration{{Subtitle: &view.Subtitle{Segments: tc.want}}})
}

func TestRefreshSetsTheRowSubtitle(t *testing.T) {
	cases := []subtitleCase{
		{
			name:    "branch with both counts",
			place:   decoratecheckout.Place{Branch: "feat/x"},
			added:   12,
			deleted: 3,
			want: []view.Segment{
				{Text: "feat/x", Tone: "muted", Mono: true},
				{Text: "+12", Tone: "positive", Mono: true},
				{Text: "-3", Tone: "negative", Mono: true},
			},
		},
		{
			name:  "branch alone",
			place: decoratecheckout.Place{Branch: "main"},
			want:  []view.Segment{{Text: "main", Tone: "muted", Mono: true}},
		},
		{
			name:  "added only",
			added: 4,
			want:  []view.Segment{{Text: "+4", Tone: "positive", Mono: true}},
		},
		{
			name:  "a row titled with its branch does not repeat it",
			place: decoratecheckout.Place{Branch: "main"},
			title: "main",
		},
		{
			name:  "a changed row titled with its branch shows only the counts",
			place: decoratecheckout.Place{Branch: "main"},
			title: "main",
			added: 4,
			want:  []view.Segment{{Text: "+4", Tone: "positive", Mono: true}},
		},
		{
			name:    "a locked branch shows no counts",
			place:   decoratecheckout.Place{Branch: "feat/x"},
			added:   12,
			deleted: 3,
			locked:  true,
			want:    []view.Segment{{Text: "feat/x", Tone: "muted", Mono: true}},
		},
		{name: "nothing to show"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRefreshClearsTheSubtitleWhenNothingIsLeftToShow(t *testing.T) {
	r := newRig(t)
	c := checkout()
	c.Added = 2
	requireNoError(t, r.service.Refresh(c, nil))
	c.Added = 0
	requireNoError(t, r.service.Refresh(c, nil))
	requireEqual(t, len(r.subtitle()), 0)
}
