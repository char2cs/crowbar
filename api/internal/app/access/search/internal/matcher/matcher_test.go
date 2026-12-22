package matcher_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/access/search/internal/matcher"
	"github.com/char2cs/crowbar/api/internal/domain/folder/ignore"
)

type builder struct{ built []ignore.Source }

func (b *builder) Build(
	sources []ignore.Source,
) ignore.Matcher {
	b.built = sources
	return nil
}

func TestNew_BuildsFromTheSourcesRelatedToTheRoot(t *testing.T) {
	matchers := &builder{}

	skipper := matcher.New(matchers, "/a/b", []ignore.Source{{Base: "/a"}, {Base: "/x"}})

	assert.NotNil(t, skipper)
	assert.Equal(t, []ignore.Source{{Base: "/a"}}, matchers.built)
}
