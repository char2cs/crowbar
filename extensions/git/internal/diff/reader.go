package diff

import (
	diffcache "github.com/char2cs/crowbar/extensions/git/internal/diff/cache"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/port"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/summary"
)

type Reader struct {
	git      port.Git
	counts   diffcache.Cache[map[string]summary.Count]
	outlines diffcache.Cache[[]scan.FileOutline]
}

func New(git port.Git) *Reader {
	return &Reader{
		git:      git,
		counts:   diffcache.New[map[string]summary.Count](),
		outlines: diffcache.New[[]scan.FileOutline](),
	}
}
