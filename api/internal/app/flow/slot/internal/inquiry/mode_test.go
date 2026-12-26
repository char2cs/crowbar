package inquiry_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot/internal/inquiry"
)

func TestParseMode(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    inquiry.Mode
		wantErr error
	}{
		{name: "new", raw: "new", want: inquiry.ModeNew},
		{name: "import", raw: "import", want: inquiry.ModeImport},
		{name: "unknown", raw: "fork", wantErr: inquiry.ErrUnknownMode},
		{name: "empty", raw: "", wantErr: inquiry.ErrUnknownMode},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := inquiry.ParseMode(tc.raw)

			require.ErrorIs(t, err, tc.wantErr)
			assert.Equal(t, tc.want, got)
		})
	}
}
