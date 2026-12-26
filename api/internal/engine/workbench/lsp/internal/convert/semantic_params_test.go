package convert_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert"
)

func TestSemanticTokensDeltaParamsCarryThePreviousResult(t *testing.T) {
	p := convert.SemanticTokensDeltaParams("/p/main.go", "r1")

	assert.Equal(t, "r1", p["previousResultId"])
	assert.Equal(t, "file:///p/main.go", objectAt(t, p, "textDocument")["uri"])
}

func TestSemanticTokensRangeParamsCarryTheRange(t *testing.T) {
	rng := span.Range{
		Start: span.Position{Line: 1, Character: 0},
		End:   span.Position{Line: 2, Character: 5},
	}
	p := convert.SemanticTokensRangeParams("/p/main.go", rng)

	r := objectAt(t, p, "range")
	assert.Equal(t, 1, objectAt(t, r, "start")["line"])
	assert.Equal(t, 5, objectAt(t, r, "end")["character"])
}
