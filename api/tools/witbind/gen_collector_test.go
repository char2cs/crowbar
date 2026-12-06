package witbind

import (
	"errors"
	"strings"
	"testing"
)

type genCollectorCase struct {
	name   string
	wit    string
	params genDirection
	result genDirection
	reason string
}

func (tc genCollectorCase) check(t *testing.T) {
	contract := loadFixture(t, map[string]string{"pkg/a.wit": genFixtureHead + tc.wit})
	iface, _ := contract.Interface("a:b/i@1.0.0")
	collector := newGenCollector()
	err := collector.collectInterface(iface, tc.params, tc.result)
	if tc.reason == "" {
		if err != nil {
			t.Fatalf("collect: %v", err)
		}
		return
	}
	if !errors.Is(err, ErrGen) || !strings.Contains(err.Error(), tc.reason) {
		t.Fatalf("error = %v, want a generate error containing %q", err, tc.reason)
	}
}

func TestGenCollector(t *testing.T) {
	cases := []genCollectorCase{
		{name: "plain types", wit: "interface i { f: func(x: list<string>) -> option<u8>; }", params: genLift, result: genLower},
		{name: "own result lowered", wit: "interface i { resource r {} f: func() -> r; }", params: genLift, result: genLower},
		{name: "own param lifted", wit: "interface i { resource r {} f: func(x: own<r>); }", params: genLift, result: genLower, reason: "own handle"},
		{name: "borrow result lowered", wit: "interface i { resource r {} f: func() -> borrow<r>; }", params: genLift, result: genLower, reason: "borrow handle"},
		{name: "resource of another interface", wit: "interface j { resource r {} }\ninterface i { use j.{r}; f: func() -> r; }", params: genLift, result: genLower, reason: "another interface"},
		{name: "too many flags", wit: "interface i { flags big { " + genLabels(33) + " } f: func(x: big); }", params: genLift, result: genLower, reason: "more than 32 labels"},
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
	contract := loadFixture(t, map[string]string{"pkg/a.wit": genFixtureHead + "interface i { f: func(x: string) -> list<u8>; }"})
	iface, _ := contract.Interface("a:b/i@1.0.0")
	collector := newGenCollector()
	if err := collector.collectInterface(iface, genLift, genLower); err != nil {
		t.Fatalf("collect: %v", err)
	}
	entries := collector.sorted()
	var keys []string
	for _, entry := range entries {
		keys = append(keys, entry.Key)
	}
	if !equalStrings(keys, []string{"ListU8", "String", "U8"}) {
		t.Fatalf("keys = %v", keys)
	}
	if !entries[1].has(genLift) || entries[1].has(genLower) {
		t.Fatalf("string directions = %+v", entries[1])
	}
	if entries[0].has(genLift) || !entries[0].has(genLower) {
		t.Fatalf("list directions = %+v", entries[0])
	}
}
