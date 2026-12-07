package variant_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestParseShard(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		want    variant.Shard
		wantErr error
	}{
		{name: "empty means the whole suite", text: "", want: variant.WholeSuite()},
		{name: "second of four", text: "2/4", want: variant.Shard{Index: 2, Total: 4}},
		{name: "zero index", text: "0/4", wantErr: variant.ErrInvalidShard},
		{name: "index past total", text: "5/4", wantErr: variant.ErrInvalidShard},
		{name: "not numbers", text: "a/b", wantErr: variant.ErrInvalidShard},
		{name: "no slash", text: "3", wantErr: variant.ErrInvalidShard},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := variant.ParseShard(tc.text)
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, got)
		})
	}
}

func ownersOf(
	id scenario.ID,
	total int,
) (
	owners int,
) {
	for index := 1; index <= total; index++ {
		if (variant.Shard{Index: index, Total: total}).Owns(id) {
			owners++
		}
	}
	return owners
}

func TestShardOwnsEachFlowOnce(t *testing.T) {
	for number := range 60 {
		id := scenario.ID(fmt.Sprintf("UF-THR-%02d", number))
		require.Equal(t, 1, ownersOf(id, 5), id)
	}
	require.True(t, variant.WholeSuite().Owns("UF-THR-01"))
}
