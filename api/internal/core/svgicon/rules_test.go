package svgicon

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoadRules_IsSharedAndComplete(t *testing.T) {
	r := loadRules()

	assert.Same(t, r, loadRules())
	assert.True(t, r.elements["svg"])
	assert.True(t, r.textOnly["title"])
	assert.True(t, r.attributes["viewBox"])
	assert.True(t, r.transformAttributes["gradientTransform"])
	assert.True(t, r.colorFunctions["rgba"])
	assert.True(t, r.transformFunctions["skewY"])
	assert.True(t, r.sameDocumentRef.MatchString("#a-1"))
	assert.True(t, r.cssFunction.MatchString("rgb("))
	assert.True(t, r.sameDocumentURL.MatchString("url(#a)"))
}
