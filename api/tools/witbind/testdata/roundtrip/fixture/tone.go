//go:build roundtrip

package fixture

import rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"

func AllTones() []rttypes.Tone {
	return []rttypes.Tone{
		rttypes.ToneNeutral,
		rttypes.ToneMuted,
		rttypes.TonePositive,
		rttypes.ToneNegative,
		rttypes.ToneWarning,
		rttypes.ToneAccent,
	}
}
