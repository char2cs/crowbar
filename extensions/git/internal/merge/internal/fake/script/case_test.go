package script_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fake/script"
)

func TestCaseRunChecksACleanMerge(t *testing.T) {
	script.Case{Name: "clean", WantCalls: []string{script.MergeCmd}}.Run(t)
}

func TestCaseRunChecksAScriptedFailure(t *testing.T) {
	script.Case{Name: "boom", Script: script.Script{Merge: script.Boom()}, WantMsg: "boom"}.Run(t)
}
