package hide_test

import (
	"bytes"
	"errors"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/job/internal/hide"
)

func TestHider_HidesAValueSplitOverTwoWrites(t *testing.T) {
	written := "a " + url.QueryEscape(secret) + " b " + secret + " c"

	for at := range len(written) {
		require.Equal(t, "a *** b *** c", shown(t, []string{secret}, written[:at], written[at:]), "split at %d", at)
	}
}

func TestHider_HidesAValueWrittenOneByteAtATime(t *testing.T) {
	got := shown(t, []string{secret}, strings.Split("a "+secret+" b", "")...)

	assert.Equal(t, "a *** b", got)
}

func TestHider_HidesAllOfTwoValuesThatOverlap(t *testing.T) {
	got := shown(t, []string{secret, other}, "[s3cr3t/t0ken+with space?&%and-more]")

	assert.Equal(t, "[***]", got)
}

func TestHider_HandsOnWhatCannotBeAValueAtOnce(t *testing.T) {
	out := &bytes.Buffer{}
	writer := hide.New([]string{secret}, out)

	_, err := writer.Write([]byte("working\n"))

	require.NoError(t, err)
	assert.Equal(t, "working\n", out.String())
}

type refusing struct {
	err error
}

func (r refusing) Write(
	[]byte,
) (
	written int,
	err error,
) {
	return 0, r.err
}

func TestHider_PassesOnWhatTheWriterRefuses(t *testing.T) {
	refused := errors.New("full")
	tests := []struct {
		name  string
		write string
	}{
		{"at once", "plain text"},
		{"when closed", "s3cr3t"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			writer := hide.New([]string{secret}, refusing{err: refused})

			_, wrote := writer.Write([]byte(tt.write))

			assert.ErrorIs(t, errors.Join(wrote, writer.Close()), refused)
		})
	}
}
