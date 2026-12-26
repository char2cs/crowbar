package matcher

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/folder/ignore"
)

func TestRelevant(
	t *testing.T,
) {
	tests := []struct {
		name  string
		root  string
		bases []string
		want  []string
	}{
		{"same path", "/a/b", []string{"/a/b"}, []string{"/a/b"}},
		{"below root", "/a/b", []string{"/a/b/c"}, []string{"/a/b/c"}},
		{"above root", "/a/b", []string{"/a"}, []string{"/a"}},
		{"sibling with shared prefix", "/a/b", []string{"/a/bc"}, nil},
		{"unrelated", "/a/b", []string{"/x"}, nil},
		{"trailing separator", "/a/b/", []string{"/a/b/c/"}, []string{"/a/b/c/"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, basesOf(relevant(tc.root, sourcesAt(tc.bases))))
		})
	}
}

func sourcesAt(
	bases []string,
) (sources []ignore.Source) {
	for _, base := range bases {
		sources = append(sources, ignore.Source{Base: base})
	}
	return sources
}

func basesOf(
	sources []ignore.Source,
) (got []string) {
	for _, source := range sources {
		got = append(got, source.Base)
	}
	return got
}
