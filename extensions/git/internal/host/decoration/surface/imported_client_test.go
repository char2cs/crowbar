package surface_test

import (
	"errors"
	"reflect"
	"testing"
	"unsafe"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"

	domaintarget "github.com/char2cs/crowbar/extensions/git/internal/decorate/target"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	domaindecoration "github.com/char2cs/crowbar/extensions/git/tests/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
)

func TestDecorateOtherFailuresStayGuestErrors(t *testing.T) {
	faults := fault.NewFaults()
	faults.Inject(fault.CallDecorationsSet, fault.NewError(fault.KindFailed, "boom"), 1)
	faults.Inject(fault.CallDecorationsClear, fault.NewError(fault.KindFailed, "boom"), 1)
	decorations := decoration.NewDecorate(domaindecoration.Table(domaindecoration.NewDecorations(faults)))
	target := domaintarget.Target{Kind: domaintarget.Folder, ID: "f"}
	for _, err := range []error{decorations.Set(target, "row.badges", nil), decorations.Clear(target, "row.badges")} {
		var failure problem.Error
		requireEqual(t, errors.As(err, &failure), true)
		requireEqual(t, failure.Kind, problem.KindFailed)
	}
}

func requireEqual[T any](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestGetReleasesEveryHostBufferOnce(t *testing.T) {
	freed := released{}
	segments := func() cm.List[types.Segment] {
		return cm.ToList([]types.Segment{{Text: handed("segment")}})
	}
	pairs := func() cm.List[[2]string] {
		return cm.ToList([][2]string{{handed("key"), handed("value")}})
	}
	held := []types.Decoration{
		types.DecorationSubtitle(types.Subtitle{Segments: segments()}),
		types.DecorationBadge(types.Badge{Icon: cm.Some(handed("icon")), Text: cm.Some(handed("text")), Tooltip: cm.Some(handed("tip"))}),
		types.DecorationChip(types.Chip{Icon: cm.Some(handed("icon")), Segments: segments(), Tooltip: cm.Some(handed("tip")), Action: cm.Some(handed("act"))}),
		types.DecorationNotice(types.Notice{Text: handed("text"), Action: cm.Some(handed("act")), TurnID: cm.Some(handed("turn")), Params: pairs()}),
		types.DecorationActions(cm.ToList([]types.ActionState{{ID: handed("id"), Label: cm.Some(handed("label")), Tooltip: cm.Some(handed("tip")), Params: pairs()}})),
	}
	client := surface.New(surface.Imports{
		Release: freed.release,
		Get: func(
			types.Target,
			string,
		) cm.List[types.Decoration] {
			return cm.ToList(held)
		},
	})
	got := client.Get(types.TargetSpace("s1"), "row.badges")
	if len(got) != len(held) || got[3].Notice().Text != "text" {
		t.Fatalf("got %d decorations", len(got))
	}
	freed.requireOnce(t, 24)
}

type released map[unsafe.Pointer]int

func (r released) release(held unsafe.Pointer) {
	r[held]++
}

func (r released) requireOnce(
	t *testing.T,
	want int,
) {
	t.Helper()
	if len(r) != want {
		t.Fatalf("released %d buffers, want %d", len(r), want)
	}
	for _, times := range r {
		if times != 1 {
			t.Fatalf("a buffer was released %d times", times)
		}
	}
}

func handed(text string) string {
	return string([]byte(text))
}
