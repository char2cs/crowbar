package probe_test

import (
	"regexp"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/probe"

	"github.com/stretchr/testify/assert"
)

func TestLiteralSections_ReturnsEveryClosedBlockBetweenTheMarkers(t *testing.T) {
	got := probe.LiteralSections("x<a>one</a>y<a>two</a>z<a>open", "<a>", "</a>")

	assert.Equal(t, []string{"one", "two"}, got)
}

func TestLiteralSections_NoMarkerYieldsNoSections(t *testing.T) {
	assert.Empty(t, probe.LiteralSections("plain", "<a>", "</a>"))
}

func TestNamedCaptures_KeepsOnlyNamedGroups(t *testing.T) {
	re := regexp.MustCompile(`(?P<key>\w+)=(\w+)`)

	got := probe.NamedCaptures(re, re.FindStringSubmatch("name=value"))

	assert.Equal(t, map[string]string{"key": "name"}, got)
}

func TestNamedCapturesBytes_MatchesTheStringForm(t *testing.T) {
	re := regexp.MustCompile(`(?P<key>\w+)=(?P<val>\w+)`)

	got := probe.NamedCapturesBytes(re, re.FindSubmatch([]byte("name=value")))

	assert.Equal(t, map[string]string{"key": "name", "val": "value"}, got)
}
