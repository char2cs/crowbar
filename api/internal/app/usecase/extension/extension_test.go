package extension_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReaderServesTheRootSnapshots(t *testing.T) {
	t.Parallel()
	reads := newRig(&fakeLife{}).reads

	assert.Equal(t, uint64(7), reads.Contributions().Revision)
	assert.Equal(t, uint64(9), reads.Catalogue().Revision)
}
