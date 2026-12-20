package adapter_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/badge"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fake/adapter"
)

type badgesCase struct {
	name    string
	items   []badge.Badge
	cleared bool
	want    int
}

func (tc badgesCase) run(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	badges := adapter.NewBadges(host.Decorations)
	if err := badges.Set("f1", tc.items); err != nil {
		t.Fatal(err)
	}
	if tc.cleared {
		if err := badges.Clear("f1"); err != nil {
			t.Fatal(err)
		}
	}
	if got := len(host.Decorations.Get(adapter.FolderTarget("f1"), adapter.BadgesSurface)); got != tc.want {
		t.Fatalf("badges = %d, want %d", got, tc.want)
	}
}

func TestBadgesSetAndClearTheRowBadges(t *testing.T) {
	cases := []badgesCase{
		{name: "set", items: []badge.Badge{{Icon: "lock", Lead: true}}, want: 1},
		{name: "cleared", items: []badge.Badge{{Icon: "lock"}}, cleared: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
