package metadata

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGet_LoadsEmbeddedMetadata(t *testing.T) {
	m := Get()
	assert.Equal(t, "Crowbar", m.Metadata.Name)
	assert.Equal(t, "0.1.0", m.Version.Number)
}

func TestGetVersion_NonEmpty(t *testing.T) {
	assert.NotEmpty(t, GetVersion())
}

func TestDefaultMetadata_Name(t *testing.T) {
	m := defaultMetadata()
	assert.Equal(t, "Crowbar", m.Metadata.Name)
	assert.Equal(t, "0.1.0", m.Version.Number)
}
