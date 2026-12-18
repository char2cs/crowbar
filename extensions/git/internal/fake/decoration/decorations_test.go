package decoration_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
)

func TestDecorations(t *testing.T) {
	folder := view.Target{Kind: view.TargetFolder, ID: "f1"}
	file := view.Target{Kind: view.TargetFile, ID: "f1", Path: "a.go"}
	badge := decoration.Decoration{Badge: &decoration.Badge{Tone: "positive"}}
	subtitle := decoration.Decoration{Subtitle: &view.Subtitle{Priority: 1}}
	cases := []struct {
		name string
		act  func(decorations *decoration.Decorations)
		want []decoration.Decoration
	}{
		{
			name: "set then get returns the items",
			act:  func(d *decoration.Decorations) { _ = d.Set(folder, "row", []decoration.Decoration{subtitle, badge}) },
			want: []decoration.Decoration{subtitle, badge},
		},
		{
			name: "set replaces the previous items",
			act: func(d *decoration.Decorations) {
				_ = d.Set(folder, "row", []decoration.Decoration{subtitle})
				_ = d.Set(folder, "row", []decoration.Decoration{badge})
			},
			want: []decoration.Decoration{badge},
		},
		{
			name: "targets are independent",
			act:  func(d *decoration.Decorations) { _ = d.Set(file, "row", []decoration.Decoration{badge}) },
		},
		{
			name: "surfaces are independent",
			act:  func(d *decoration.Decorations) { _ = d.Set(folder, "header", []decoration.Decoration{badge}) },
		},
		{
			name: "clear removes the items",
			act: func(d *decoration.Decorations) {
				_ = d.Set(folder, "row", []decoration.Decoration{badge})
				_ = d.Clear(folder, "row")
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			decorations := decoration.NewDecorations(fault.NewFaults())
			tc.act(decorations)
			expect.Equal(t, decorations.Get(folder, "row"), tc.want)
		})
	}
}

func TestDecorationsInjectedFaults(t *testing.T) {
	faults := fault.NewFaults()
	decorations := decoration.NewDecorations(faults)
	faults.Inject(fault.CallDecorationsSet, fault.NewError(fault.KindFull, "slots"), 1)
	target := view.Target{Kind: view.TargetSpace, ID: "s1"}
	expect.Kind(t, decorations.Set(target, "row", nil), fault.KindFull)
	faults.Inject(fault.CallDecorationsClear, fault.NewError(fault.KindUnavailable, "down"), 1)
	expect.Kind(t, decorations.Clear(target, "row"), fault.KindUnavailable)
}
