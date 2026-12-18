package behaviour

import (
	"errors"
	"fmt"
	"strings"
)

const (
	ScriptName    = "fake"
	FlagRefuse    = "refuse"
	FlagNoRepo    = "norepo"
	FlagNoThread  = "nothread"
	FlagNoFolder  = "nofolder"
	FlagBadTree   = "badtree"
	FlagTorn      = "torn"
	FlagTwice     = "twice"
	FlagLive      = "live"
	FlagSkipFirst = "skip1"
	FlagCrash     = "crash"
	FlagSigKill   = "sigkill"
	ScriptSplit   = ","
	CrashStatus   = 3
)

var errUnknownFlag = errors.New("fake daemon: unknown behaviour flag")

type FakeBehaviour struct {
	Refuse    bool
	NoRepo    bool
	NoThread  bool
	NoFolder  bool
	BadTree   bool
	Torn      bool
	Twice     bool
	Live      bool
	SkipFirst bool
	Crash     bool
	SigKill   bool
}

func ParseBehaviour(
	script string,
) (
	behaviour FakeBehaviour,
	err error,
) {
	switches := map[string]*bool{
		FlagRefuse:    &behaviour.Refuse,
		FlagNoRepo:    &behaviour.NoRepo,
		FlagNoThread:  &behaviour.NoThread,
		FlagNoFolder:  &behaviour.NoFolder,
		FlagBadTree:   &behaviour.BadTree,
		FlagTorn:      &behaviour.Torn,
		FlagTwice:     &behaviour.Twice,
		FlagLive:      &behaviour.Live,
		FlagSkipFirst: &behaviour.SkipFirst,
		FlagCrash:     &behaviour.Crash,
		FlagSigKill:   &behaviour.SigKill,
	}
	for _, name := range strings.Split(script, ScriptSplit) {
		if name == ScriptName {
			continue
		}
		enabled, known := switches[name]
		if !known {
			return FakeBehaviour{}, fmt.Errorf("parse %q: %w", name, errUnknownFlag)
		}
		*enabled = true
	}
	return behaviour, nil
}
