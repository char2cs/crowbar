package disrupt

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"time"
)

const (
	EnvSeed     = "CROWBAR_STORM_SEED"
	seedBase    = 10
	seedBits    = 64
	streamSalt  = 0x9e3779b97f4a7c15
	shortestGap = time.Millisecond
)

var ErrBadSeed = errors.New("storm: seed must be an unsigned integer")

type Schedule struct {
	Seed uint64
	Gaps []time.Duration
}

func NewSchedule(
	seed uint64,
	kills int,
	longestGap time.Duration,
) Schedule {
	source := rand.New(rand.NewPCG(seed, seed^streamSalt))
	gaps := make([]time.Duration, 0, kills)
	for range kills {
		gaps = append(gaps, shortestGap+time.Duration(source.Int64N(int64(longestGap))))
	}
	return Schedule{Seed: seed, Gaps: gaps}
}

func SeedFrom(
	lookup func(string) string,
	random func() uint64,
) (
	seed uint64,
	err error,
) {
	text := strings.TrimSpace(lookup(EnvSeed))
	if text == "" {
		return random(), nil
	}
	seed, err = strconv.ParseUint(text, seedBase, seedBits)
	if err != nil {
		return 0, fmt.Errorf("seed from %s=%q: %w", EnvSeed, text, ErrBadSeed)
	}
	return seed, nil
}

func (s Schedule) String() string {
	return fmt.Sprintf("%s=%d gaps=%v", EnvSeed, s.Seed, s.Gaps)
}
