package attachment_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNew_TheBuiltServiceRefusesAnUploadThatWasNeverBegun(t *testing.T) {
	_, err := newAttachments(t).Complete("t1", "u1", "note.txt", 4)

	require.Error(t, err)
}
