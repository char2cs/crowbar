package escape

import (
	"strconv"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/sequence"
)

const (
	stripGround = iota
	stripEsc
	stripOSCCode
	stripOSCDiscard
	stripOSCDiscardEsc
	stripOSCPass
	stripOSCPassEsc
)

func (s *Stripper) Strip(
	p []byte,
) (out []byte) {
	out = make([]byte, 0, len(p))
	for _, c := range p {
		out = s.stripStep(out, c)
	}
	return out
}

func (s *Stripper) Reset() {
	s.state = stripGround
	s.withheld = s.withheld[:0]
	s.code = s.code[:0]
}

func (s *Stripper) stripStep(
	out []byte,
	c byte,
) []byte {
	switch s.state {
	case stripGround:
		return s.stripFromGround(out, c)
	case stripEsc:
		return s.stripFromEsc(out, c)
	case stripOSCCode:
		return s.stripFromOSCCode(out, c)
	case stripOSCDiscard:
		return s.stripFromDiscard(out, c)
	case stripOSCDiscardEsc:
		return s.stripFromDiscardEsc(out, c)
	case stripOSCPass:
		return s.stripFromPass(out, c)
	default:
		return s.stripFromPassEsc(out, c)
	}
}

func (s *Stripper) stripFromGround(
	out []byte,
	c byte,
) []byte {
	if c == sequence.ControlEscape {
		s.withheld = append(s.withheld[:0], c)
		s.state = stripEsc
		return out
	}
	return append(out, c)
}

func (s *Stripper) stripFromEsc(
	out []byte,
	c byte,
) []byte {
	if c == ']' {
		s.withheld = append(s.withheld, c)
		s.code = s.code[:0]
		s.state = stripOSCCode
		return out
	}
	out = s.flushWithheld(out)
	s.state = stripGround
	return s.stripStep(out, c)
}

func (s *Stripper) stripFromOSCCode(
	out []byte,
	c byte,
) []byte {
	if c >= '0' && c <= '9' {
		s.withheld = append(s.withheld, c)
		s.code = append(s.code, c)
		return out
	}
	if s.oscCodeIsTitle() {
		s.withheld = s.withheld[:0]
		s.state = stripOSCDiscard
		return s.stripFromDiscard(out, c)
	}
	out = s.flushWithheld(out)
	s.state = stripOSCPass
	return s.stripFromPass(out, c)
}

func (s *Stripper) oscCodeIsTitle() bool {
	code, err := strconv.Atoi(string(s.code))
	if err != nil {
		return false
	}
	return code == sequence.OSCCodeIconAndTitle || code == sequence.OSCCodeIcon || code == sequence.OSCCodeTitle
}

func (s *Stripper) stripFromDiscard(
	out []byte,
	c byte,
) []byte {
	switch c {
	case sequence.ControlBell:
		s.state = stripGround
	case sequence.ControlEscape:
		s.state = stripOSCDiscardEsc
	case sequence.ControlCancel, sequence.ControlSubstitute:
		s.state = stripGround
	}
	return out
}

func (s *Stripper) stripFromDiscardEsc(
	out []byte,
	c byte,
) []byte {
	if c == '\\' {
		s.state = stripGround
		return out
	}
	s.state = stripOSCDiscard
	return s.stripFromDiscard(out, c)
}

func (s *Stripper) stripFromPass(
	out []byte,
	c byte,
) []byte {
	out = append(out, c)
	switch c {
	case sequence.ControlBell, sequence.ControlCancel, sequence.ControlSubstitute:
		s.state = stripGround
	case sequence.ControlEscape:
		s.state = stripOSCPassEsc
	}
	return out
}

func (s *Stripper) stripFromPassEsc(
	out []byte,
	c byte,
) []byte {
	if c == '\\' {
		out = append(out, c)
		s.state = stripGround
		return out
	}
	s.state = stripOSCPass
	return s.stripFromPass(out, c)
}

func (s *Stripper) flushWithheld(
	out []byte,
) []byte {
	out = append(out, s.withheld...)
	s.withheld = s.withheld[:0]
	return out
}

type Stripper struct {
	state    int
	withheld []byte
	code     []byte
}
