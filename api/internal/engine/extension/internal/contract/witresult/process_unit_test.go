package witresult_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/witresult"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
)

func TestUnitResultsReportSuccessAndFailure(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "no error", err: nil},
		{name: "an error", err: errors.New("outside the roots"), want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := witresult.Unit(tt.err)

			require.Equal(t, tt.want, result.Failed)
			require.Equal(t, tt.want, result.Err != nil)
			require.Equal(t, witabi.Unit{}, result.Ok)
		})
	}
}
