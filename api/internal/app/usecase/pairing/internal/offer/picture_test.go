package offer_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"rsc.io/qr/coding"

	"github.com/char2cs/crowbar/api/internal/app/usecase/pairing/internal/offer"
)

const (
	smallestSide  = 21
	sideStep      = 4
	masks         = 8
	byteMode      = 4
	longCountFrom = 10
)

func TestPictureIsASquareOfDarkAndLightWithoutMargin(t *testing.T) {
	_, rows, err := offer.Compose("Studio Mac", "482913", digest, []string{"192.168.1.20:3737"})

	require.NoError(t, err)
	require.GreaterOrEqual(t, len(rows), smallestSide)
	for _, row := range rows {
		assert.Len(t, row, len(rows))
		assert.Empty(t, nonModules(row))
	}
	assert.Equal(t, "1111111", rows[0][:7])
}

func nonModules(row string) (
	others []rune,
) {
	for _, module := range row {
		if module != '0' && module != '1' {
			others = append(others, module)
		}
	}
	return others
}

func scanned(
	t *testing.T,
	rows []string,
) string {
	t.Helper()
	version := coding.Version((len(rows)-smallestSide)/sideStep + 1)
	plan := planOf(t, version, rows)
	data := make([]byte, plan.DataBytes)
	for y, row := range plan.Pixel {
		for x, pixel := range row {
			readModule(data, pixel, rows[y][x])
		}
	}
	return text(t, version, data)
}

func planOf(
	t *testing.T,
	version coding.Version,
	rows []string,
) *coding.Plan {
	t.Helper()
	for mask := range coding.Mask(masks) {
		plan, err := coding.NewPlan(version, coding.M, mask)
		require.NoError(t, err)
		require.Len(t, rows, len(plan.Pixel))
		if fixedModulesMatch(plan, rows) {
			return plan
		}
	}
	require.FailNow(t, "no mask of level M draws these fixed modules")
	return nil
}

func fixedModulesMatch(
	plan *coding.Plan,
	rows []string,
) bool {
	for y, row := range plan.Pixel {
		if !rowMatches(row, rows[y]) {
			return false
		}
	}
	return true
}

func rowMatches(
	pixels []coding.Pixel,
	row string,
) bool {
	for x, pixel := range pixels {
		carries := pixel.Role() == coding.Data || pixel.Role() == coding.Check || pixel.Role() == coding.Extra
		if !carries && (pixel&coding.Black != 0) != (row[x] == '1') {
			return false
		}
	}
	return true
}

func readModule(
	data []byte,
	pixel coding.Pixel,
	module byte,
) {
	at := int(pixel.Offset())
	set := (module == '1') != (pixel&coding.Black != 0)
	if pixel.Role() == coding.Data && set {
		data[at/8] |= 0x80 >> (at % 8)
	}
}

func text(
	t *testing.T,
	version coding.Version,
	data []byte,
) string {
	t.Helper()
	at := 0
	take := func(count int) (value int) {
		for range count {
			value = value<<1 | int(data[at/8]>>(7-at%8)&1)
			at++
		}
		return value
	}
	require.Equal(t, byteMode, take(4))
	countBits := 8
	if version >= longCountFrom {
		countBits = 16
	}
	out := make([]byte, take(countBits))
	for i := range out {
		out[i] = byte(take(8))
	}
	return string(out)
}
