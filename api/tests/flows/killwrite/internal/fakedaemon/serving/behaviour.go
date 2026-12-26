package serving

import (
	"errors"
	"fmt"
	"strings"
)

const (
	ScriptName  = "fake"
	Refuse      = "refuse"
	NoRepo      = "norepo"
	NoThread    = "nothread"
	NoFolder    = "nofolder"
	BadTree     = "badtree"
	Torn        = "torn"
	Twice       = "twice"
	Live        = "live"
	SkipFirst   = "skip1"
	Crash       = "crash"
	SigKill     = "sigkill"
	Later       = "later"
	Deaf        = "deaf"
	ScriptSplit = ","
)

var ErrUnknown = errors.New("fake daemon: unknown behaviour flag")

type Behaviour struct {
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
	Later     bool
	Deaf      bool
}

func ParseBehaviour(
	script string,
) (
	set Behaviour,
	err error,
) {
	switches := map[string]*bool{
		Refuse:    &set.Refuse,
		NoRepo:    &set.NoRepo,
		NoThread:  &set.NoThread,
		NoFolder:  &set.NoFolder,
		BadTree:   &set.BadTree,
		Torn:      &set.Torn,
		Twice:     &set.Twice,
		Live:      &set.Live,
		SkipFirst: &set.SkipFirst,
		Crash:     &set.Crash,
		SigKill:   &set.SigKill,
		Later:     &set.Later,
		Deaf:      &set.Deaf,
	}
	for _, name := range strings.Split(script, ScriptSplit) {
		if name == ScriptName {
			continue
		}
		enabled, known := switches[name]
		if !known {
			return Behaviour{}, fmt.Errorf("parse %q: %w", name, ErrUnknown)
		}
		*enabled = true
	}
	return set, nil
}
