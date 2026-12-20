package collect

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/entry"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/spec"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/contract"
)

type genCollectorCase struct {
	name   string
	wit    string
	params entry.Direction
	result entry.Direction
	reason string
}

func (tc genCollectorCase) check(t *testing.T) {
	loaded := loadFixture(t, map[string]string{"pkg/a.wit": genFixtureHead + tc.wit})
	iface, _ := loaded.Interface("a:b/i@1.0.0")
	collector := New()
	err := collector.CollectInterface(iface, tc.params, tc.result)
	if tc.reason == "" {
		if err != nil {
			t.Fatalf("collect: %v", err)
		}
		return
	}
	if !errors.Is(err, spec.ErrGen) || !strings.Contains(err.Error(), tc.reason) {
		t.Fatalf("error = %v, want a generate error containing %q", err, tc.reason)
	}
}

func TestGenCollector(t *testing.T) {
	cases := []genCollectorCase{
		{name: "plain types", wit: "interface i { f: func(x: list<string>) -> option<u8>; }", params: entry.Lift, result: entry.Lower},
		{name: "own result lowered", wit: "interface i { resource r {} f: func() -> r; }", params: entry.Lift, result: entry.Lower},
		{name: "own param lifted", wit: "interface i { resource r {} f: func(x: own<r>); }", params: entry.Lift, result: entry.Lower, reason: "own handle"},
		{name: "borrow result lowered", wit: "interface i { resource r {} f: func() -> borrow<r>; }", params: entry.Lift, result: entry.Lower, reason: "borrow handle"},
		{name: "resource of another interface", wit: "interface j { resource r {} }\ninterface i { use j.{r}; f: func() -> r; }", params: entry.Lift, result: entry.Lower, reason: "another interface"},
		{name: "too many flags", wit: "interface i { flags big { " + genLabels(33) + " } f: func(x: big); }", params: entry.Lift, result: entry.Lower, reason: "more than 32 labels"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

func genLabels(count int) string {
	var labels []string
	for index := range count {
		labels = append(labels, "l"+strings.Repeat("x", index+1))
	}
	return strings.Join(labels, ", ")
}

func TestGenCollectorSortsAndMarksDirections(t *testing.T) {
	loaded := loadFixture(t, map[string]string{"pkg/a.wit": genFixtureHead + "interface i { f: func(x: string) -> list<u8>; }"})
	iface, _ := loaded.Interface("a:b/i@1.0.0")
	collector := New()
	if err := collector.CollectInterface(iface, entry.Lift, entry.Lower); err != nil {
		t.Fatalf("collect: %v", err)
	}
	entries := collector.Sorted()
	var keys []string
	for _, item := range entries {
		keys = append(keys, item.Key)
	}
	if !slices.Equal(keys, []string{"ListU8", "String", "U8"}) {
		t.Fatalf("keys = %v", keys)
	}
	if !entries[1].Has(entry.Lift) || entries[1].Has(entry.Lower) {
		t.Fatalf("string directions = %+v", entries[1])
	}
	if entries[0].Has(entry.Lift) || !entries[0].Has(entry.Lower) {
		t.Fatalf("list directions = %+v", entries[0])
	}
}

const (
	genTestWorld   = "a:b/w"
	genFixtureHead = "package a:b@1.0.0;\n"
)

func fixtureFS(files map[string]string) (fsys fstest.MapFS) {
	fsys = fstest.MapFS{}
	for name, content := range files {
		fsys[name] = &fstest.MapFile{Data: []byte(content)}
	}
	return fsys
}

func loadFixture(
	t *testing.T,
	files map[string]string,
) *contract.Contract {
	t.Helper()
	loaded, err := wit.Load(fixtureFS(files), "pkg")
	if err != nil {
		t.Fatalf("LoadWit: %v", err)
	}
	return loaded
}
