package fake_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func TestDecorations(t *testing.T) {
	folder := fake.Target{Kind: fake.TargetFolder, ID: "f1"}
	file := fake.Target{Kind: fake.TargetFile, ID: "f1", Path: "a.go"}
	badge := fake.Decoration{Badge: &fake.Badge{Tone: "positive"}}
	subtitle := fake.Decoration{Subtitle: &fake.Subtitle{Priority: 1}}
	cases := []struct {
		name string
		act  func(decorations *fake.Decorations)
		want []fake.Decoration
	}{
		{
			name: "set then get returns the items",
			act:  func(d *fake.Decorations) { _ = d.Set(folder, "row", []fake.Decoration{subtitle, badge}) },
			want: []fake.Decoration{subtitle, badge},
		},
		{
			name: "set replaces the previous items",
			act: func(d *fake.Decorations) {
				_ = d.Set(folder, "row", []fake.Decoration{subtitle})
				_ = d.Set(folder, "row", []fake.Decoration{badge})
			},
			want: []fake.Decoration{badge},
		},
		{
			name: "targets are independent",
			act:  func(d *fake.Decorations) { _ = d.Set(file, "row", []fake.Decoration{badge}) },
		},
		{
			name: "surfaces are independent",
			act:  func(d *fake.Decorations) { _ = d.Set(folder, "header", []fake.Decoration{badge}) },
		},
		{
			name: "clear removes the items",
			act: func(d *fake.Decorations) {
				_ = d.Set(folder, "row", []fake.Decoration{badge})
				_ = d.Clear(folder, "row")
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			decorations := fake.NewDecorations(fake.NewFaults())
			tc.act(decorations)
			requireEqual(t, decorations.Get(folder, "row"), tc.want)
		})
	}
}

func TestDecorationsInjectedFaults(t *testing.T) {
	faults := fake.NewFaults()
	decorations := fake.NewDecorations(faults)
	faults.Inject(fake.CallDecorationsSet, fake.NewError(fake.KindFull, "slots"), 1)
	target := fake.Target{Kind: fake.TargetSpace, ID: "s1"}
	requireKind(t, decorations.Set(target, "row", nil), fake.KindFull)
	faults.Inject(fake.CallDecorationsClear, fake.NewError(fake.KindUnavailable, "down"), 1)
	requireKind(t, decorations.Clear(target, "row"), fake.KindUnavailable)
}
