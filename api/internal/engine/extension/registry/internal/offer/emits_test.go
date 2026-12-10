package offer_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/offer"
)

func TestEmits(t *testing.T) {
	got, _ := read(t)

	assert.Equal(t, []offer.Event{{
		Name:   "git.review-changed",
		Schema: []byte("schema:events/review-changed.schema.json"),
	}}, got.Emits)
}
