package file_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	accesssearch "github.com/char2cs/crowbar/api/internal/app/access/search"
	"github.com/char2cs/crowbar/api/internal/domain/folder/ignore"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file"
)

var _ accesssearch.Matchers = file.NewMatchers()

func TestMatchers_Build(t *testing.T) {
	base := filepath.Join(string(filepath.Separator), "space", "wt")
	tests := []struct {
		name     string
		sources  []ignore.Source
		path     string
		match    func(ignore.Matcher, string) bool
		wantSkip bool
	}{
		{name: "no sources skips the default excludes", path: filepath.Join(base, ".git"), match: ignore.Matcher.MatchDir, wantSkip: true},
		{name: "no sources keeps ordinary files", path: filepath.Join(base, "a.go"), match: ignore.Matcher.MatchFile},
		{name: "pushed pattern skips a file", sources: []ignore.Source{{Base: base, Lines: []string{"*.log"}}}, path: filepath.Join(base, "x.log"), match: ignore.Matcher.MatchFile, wantSkip: true},
		{name: "pushed dir pattern skips a dir", sources: []ignore.Source{{Base: base, Lines: []string{"build/"}}}, path: filepath.Join(base, "build"), match: ignore.Matcher.MatchDir, wantSkip: true},
		{name: "pattern does not reach outside its base", sources: []ignore.Source{{Base: base, Lines: []string{"*.log"}}}, path: filepath.Join(string(filepath.Separator), "other", "x.log"), match: ignore.Matcher.MatchFile},
		{name: "negation re-includes", sources: []ignore.Source{{Base: base, Lines: []string{"*.log", "!keep.log"}}}, path: filepath.Join(base, "keep.log"), match: ignore.Matcher.MatchFile},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.wantSkip, tt.match(file.NewMatchers().Build(tt.sources), tt.path))
		})
	}
}
