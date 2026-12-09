package decorate_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

type subtitleCase struct {
	name    string
	place   decorate.Place
	added   int
	deleted int
	want    []fake.Segment
}

func (tc subtitleCase) run(t *testing.T) {
	r := newRig(t)
	c := checkout()
	c.Place, c.Added, c.Deleted = tc.place, tc.added, tc.deleted
	requireNoError(t, r.service.Refresh(c, nil))
	if tc.want == nil {
		requireEqual(t, len(r.subtitle()), 0)
		return
	}
	requireEqual(t, r.subtitle(), []fake.Decoration{{Subtitle: &fake.Subtitle{Segments: tc.want}}})
}

func TestRefreshSetsTheRowSubtitle(t *testing.T) {
	cases := []subtitleCase{
		{
			name:    "branch with both counts",
			place:   decorate.Place{Branch: "feat/x"},
			added:   12,
			deleted: 3,
			want: []fake.Segment{
				{Text: "feat/x", Tone: "muted", Mono: true},
				{Text: "+12", Tone: "positive", Mono: true},
				{Text: "-3", Tone: "negative", Mono: true},
			},
		},
		{
			name:  "branch alone",
			place: decorate.Place{Branch: "main"},
			want:  []fake.Segment{{Text: "main", Tone: "muted", Mono: true}},
		},
		{
			name:  "added only",
			added: 4,
			want:  []fake.Segment{{Text: "+4", Tone: "positive", Mono: true}},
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
