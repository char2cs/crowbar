package killwrite_test

import (
	"errors"
	"fmt"
	"strings"
)

const (
	fakeScriptName  = "fake"
	flagRefuse      = "refuse"
	flagNoRepo      = "norepo"
	flagNoThread    = "nothread"
	flagNoFolder    = "nofolder"
	flagBadTree     = "badtree"
	flagTorn        = "torn"
	flagTwice       = "twice"
	flagLive        = "live"
	flagSkipFirst   = "skip1"
	flagCrash       = "crash"
	flagSigKill     = "sigkill"
	fakeScriptSplit = ","
)

var errUnknownFlag = errors.New("fake daemon: unknown behaviour flag")

type fakeBehaviour struct {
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

func parseBehaviour(
	script string,
) (
	behaviour fakeBehaviour,
	err error,
) {
	switches := map[string]*bool{
		flagRefuse:    &behaviour.Refuse,
		flagNoRepo:    &behaviour.NoRepo,
		flagNoThread:  &behaviour.NoThread,
		flagNoFolder:  &behaviour.NoFolder,
		flagBadTree:   &behaviour.BadTree,
		flagTorn:      &behaviour.Torn,
		flagTwice:     &behaviour.Twice,
		flagLive:      &behaviour.Live,
		flagSkipFirst: &behaviour.SkipFirst,
		flagCrash:     &behaviour.Crash,
		flagSigKill:   &behaviour.SigKill,
	}
	for _, name := range strings.Split(script, fakeScriptSplit) {
		if name == fakeScriptName {
			continue
		}
		enabled, known := switches[name]
		if !known {
			return fakeBehaviour{}, fmt.Errorf("parse %q: %w", name, errUnknownFlag)
		}
		*enabled = true
	}
	return behaviour, nil
}
