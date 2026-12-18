package rig

import (
	"slices"
	"testing"
)

func TestMarkedPathsRecordsPathsPerFolder(t *testing.T) {
	marked := markedPaths{byFolder: map[string][]string{}}
	if err := marked.Record("f", []string{"a"}); err != nil {
		t.Fatalf("Record: %v", err)
	}
	got, err := marked.Badged("f")
	if err != nil || !slices.Equal(got, []string{"a"}) {
		t.Fatalf("Badged = %v, %v", got, err)
	}
	if got, _ = marked.Badged("other"); len(got) != 0 {
		t.Fatalf("Badged of another folder = %v", got)
	}
}
