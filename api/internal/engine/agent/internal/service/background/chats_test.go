package background_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/background"
)

func TestNew_OffersOneServiceForStartingAndReading(t *testing.T) {
	chats := background.New(background.Deps{})

	assert.Implements(t, (*background.Starter)(nil), chats)
	assert.Implements(t, (*background.Halter)(nil), chats)
	assert.Implements(t, (*background.Reader)(nil), chats)
	assert.Implements(t, (*background.Catalog)(nil), chats)
}
