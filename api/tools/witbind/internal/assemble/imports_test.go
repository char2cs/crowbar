package assemble

import (
	"strings"
	"testing"
)

type genImportBlockCase struct {
	name string
	body string
	has  []string
	not  []string
}

func (tc genImportBlockCase) check(t *testing.T) {
	block := genImportBlock(tc.body, Imports{Base: "example.com/b", Siblings: []string{"types", "abi"}})
	for _, want := range tc.has {
		if !strings.Contains(block, want) {
			t.Fatalf("block lacks %s: %s", want, block)
		}
	}
	for _, unwanted := range tc.not {
		if strings.Contains(block, unwanted) {
			t.Fatalf("block has %s: %s", unwanted, block)
		}
	}
}

func TestImportBlock(t *testing.T) {
	cases := []genImportBlockCase{
		{name: "none", body: "var x = 1", not: []string{"context", "fmt", "wacogo", "math"}},
		{name: "standard", body: "context.Background(); fmt.Sprint(); errors.New(); math.Pi", has: []string{`"context"`, `"fmt"`, `"errors"`, `"math"`}},
		{name: "module", body: "host.Func; wacogo.Engine", has: []string{genHostPath, genWacogoPath}},
		{name: "sibling", body: "types.Error{}; abi.Unit{}; b.types.Close()", has: []string{`"example.com/b/types"`, `"example.com/b/abi"`}},
		{name: "sibling method is not a package", body: "b.types.Close()", not: []string{`"example.com/b/types"`}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
