package collect

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/spec"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/contract"
)

type genCollectorCase struct {
	name   string
	wit    string
	params Direction
	result Direction
	reason string
}

func (tc genCollectorCase) check(t *testing.T) {
	contract := loadFixture(t, map[string]string{"pkg/a.wit": fixtureHead + tc.wit})
	iface, _ := contract.Interface("a:b/i@1.0.0")
	collector := NewPlan(iface, &Requirements{})
	err := collector.CollectInterface(iface, tc.params, tc.result)
	if tc.reason == "" {
		if err != nil {
			t.Fatalf("collect: %v", err)
		}
		return
	}
	if !errors.Is(err, spec.Err) || !strings.Contains(err.Error(), tc.reason) {
		t.Fatalf("error = %v, want a generate error containing %q", err, tc.reason)
	}
}

func TestCollector(t *testing.T) {
	cases := []genCollectorCase{
		{name: "plain types", wit: "interface i { f: func(x: list<string>) -> option<u8>; }", params: Lift, result: Lower},
		{name: "own result lowered", wit: "interface i { resource r {} f: func() -> r; }", params: Lift, result: Lower},
		{name: "own param lifted", wit: "interface i { resource r {} f: func(x: own<r>); }", params: Lift, result: Lower, reason: "own handle"},
		{name: "borrow result lowered", wit: "interface i { resource r {} f: func() -> borrow<r>; }", params: Lift, result: Lower, reason: "borrow handle"},
		{name: "resource of another interface", wit: "interface j { resource r {} }\ninterface i { use j.{r}; f: func() -> r; }", params: Lift, result: Lower, reason: "another interface"},
		{name: "too many flags", wit: "interface i { flags big { " + genLabels(33) + " } f: func(x: big); }", params: Lift, result: Lower, reason: "more than 32 labels"},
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

func TestCollectorSortsAndMarksDirections(t *testing.T) {
	contract := loadFixture(t, map[string]string{"pkg/a.wit": fixtureHead + "interface i { f: func(x: string) -> list<u8>; }"})
	iface, _ := contract.Interface("a:b/i@1.0.0")
	collector := NewPlan(iface, &Requirements{})
	if err := collector.CollectInterface(iface, Lift, Lower); err != nil {
		t.Fatalf("collect: %v", err)
	}
	entries := collector.Sorted()
	var keys []string
	for _, entry := range entries {
		keys = append(keys, entry.Key)
	}
	if !slices.Equal(keys, []string{"ListU8", "String", "U8"}) {
		t.Fatalf("keys = %v", keys)
	}
	if !entries[1].has(Lift) || entries[1].has(Lower) {
		t.Fatalf("string directions = %+v", entries[1])
	}
	if entries[0].has(Lift) || !entries[0].has(Lower) {
		t.Fatalf("list directions = %+v", entries[0])
	}
}

const (
	fixtureHead  = "package a:b@1.0.0;\n"
	fixtureWorld = "a:b/w"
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
		t.Fatalf("load: %v", err)
	}
	return loaded
}
