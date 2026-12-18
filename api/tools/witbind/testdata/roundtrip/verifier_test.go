//go:build roundtrip

package roundtrip

import (
	"testing"

	"github.com/stretchr/testify/assert"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

func TestVerifierReplyMatch(t *testing.T) {
	verifier := &Verifier{}
	result, err := reply(verifier, "label", []string{"a"}, []string{"a"}, "value")
	assert.NoError(t, err)
	assert.False(t, result.Failed)
	assert.Equal(t, "value", result.Ok)
	assert.Empty(t, verifier.Failures())
}

func TestVerifierReplyMismatch(t *testing.T) {
	verifier := &Verifier{}
	result, err := reply(verifier, "label", []string{"b"}, []string{"a"}, "value")
	assert.NoError(t, err)
	assert.True(t, result.Failed)
	assert.Equal(t, rttypes.ErrorFailed{Value: "mismatch: label"}, result.Err)
	assert.Len(t, verifier.Failures(), 1)
}

func TestVerifierReplyUnit(t *testing.T) {
	verifier := &Verifier{}
	result, err := replyUnit(verifier, "label", 1, 1)
	assert.NoError(t, err)
	assert.False(t, result.Failed)
	assert.Empty(t, verifier.Failures())
}

func TestUnitAndPair(t *testing.T) {
	result, err := unit()
	assert.NoError(t, err)
	assert.False(t, result.Failed)
	assert.Equal(t, rtabi.Tuple2[string, string]{F0: "a", F1: "b"}, pair("a", "b"))
}
