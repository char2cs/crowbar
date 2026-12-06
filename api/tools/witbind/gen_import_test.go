package witbind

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
	block := genImportBlock(tc.body)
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

func TestGenImportBlock(t *testing.T) {
	cases := []genImportBlockCase{
		{name: "none", body: "var x = 1", not: []string{"context", "fmt", "wacogo", "math"}},
		{name: "standard", body: "context.Background(); fmt.Sprint(); errors.New(); math.Pi", has: []string{`"context"`, `"fmt"`, `"errors"`, `"math"`}},
		{name: "module", body: "host.Func; wacogo.Engine", has: []string{genHostPath, genWacogoPath}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}
