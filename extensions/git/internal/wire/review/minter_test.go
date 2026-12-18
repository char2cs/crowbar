package review_test

import (
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/clock"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/review"
)

type countingNames struct {
	drawn int
}

func (n *countingNames) Short() string {
	n.drawn++
	return fmt.Sprintf("%02dabce", n.drawn)
}

func TestMintJoinsFourShortNamesIntoOneID(t *testing.T) {
	names := &countingNames{}
	deps := wire.NewDeps(wire.Ports{Names: names, Clock: clock.NewClock(startTime())})
	wants := []string{"01abce02abce03abce04abce", "05abce06abce07abce08abce"}
	for _, want := range wants {
		if got := deps.Minter.Mint(); got != want {
			t.Fatalf("Mint() = %q, want %q", got, want)
		}
	}
}
