package parse_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/parse"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/decode"
)

func TestParse_AnUnreadableIDIsReportedBesideTheGlyphError(t *testing.T) {
	bad := replaceOnce(minimalDescriptor, "id: acme", "id: [acme]")
	bad = replaceOnce(bad, "map: { session_id: thread.id }", "map: { session_id: thread.id || thread.sid }")

	_, err := parse.Parse([]byte(bad))

	var glyph *decode.AlternationGlyphError
	require.ErrorAs(t, err, &glyph)
	var typeErr *yaml.TypeError
	assert.ErrorAs(t, err, &typeErr, "the failed id read must be reported with the glyph error")
}

func TestParse_RefusesWhatItCannotDecode(t *testing.T) {
	tests := []struct {
		name     string
		document string
		want     string
		invalid  bool
	}{
		{name: "malformed yaml", document: "id: [", want: "descriptor: parse:"},
		{name: "a missing id", document: "display_name: Acme\n", want: "missing id", invalid: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parse.Parse([]byte(tc.document))

			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.want)
			assert.Equal(t, tc.invalid, errors.Is(err, text.ErrInvalidDescriptor))
		})
	}
}
