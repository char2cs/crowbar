package escape

import (
	"bytes"
	"math/bits"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/decmode"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/screen/sequence"
)

const maxEscanParams = 64

const maxEscanOSCText = 4096

const (
	escGround = iota
	escEsc
	escSCSG0
	escSCSG1
	escCSI
	escOSC
	escOSCEsc
	escIntermediate
	escString
)

func (s *Scanner) Scan(
	p []byte,
) {
	for _, c := range p {
		s.escanStep(c)
	}
}

func (s *Scanner) Open() bool {
	return s.state != escGround || s.runeTail > 0
}

func (s *Scanner) Reset() {
	s.state = escGround
	s.runeTail = 0
	s.params = s.params[:0]
	s.private = false
	s.osc = s.osc[:0]
}

func (s *Scanner) escanStep(
	c byte,
) {
	switch s.state {
	case escGround:
		s.escanFromGround(c)
	case escEsc:
		s.escanFromEsc(c)
	case escSCSG0:
		s.escanFromSCS(c, decmode.CharsetSlotG0)
	case escSCSG1:
		s.escanFromSCS(c, decmode.CharsetSlotG1)
	case escCSI:
		s.escanFromCSI(c)
	case escOSC:
		s.escanFromOSC(c)
	case escIntermediate:
		s.escanFromIntermediate(c)
	case escString:
		s.escanFromString(c)
	default:
		s.escanFromOSCEsc(c)
	}
}

func (s *Scanner) escanFromGround(
	c byte,
) {
	if c >= utf8.RuneSelf {
		s.runeTail = tailAfter(c, s.runeTail)
		return
	}
	s.runeTail = 0
	switch c {
	case sequence.ControlShiftOut:
		s.shadow.GlLock = 1
	case sequence.ControlShiftIn:
		s.shadow.GlLock = 0
	case sequence.ControlEscape:
		s.state = escEsc
	}
}

func tailAfter(
	c byte,
	tail int,
) int {
	if width := bits.LeadingZeros8(^c); width > 1 {
		return width - 1
	}
	return max(tail-1, 0)
}

func (s *Scanner) escanFromEsc(
	c byte,
) {
	switch c {
	case '(':
		s.state = escSCSG0
	case ')':
		s.state = escSCSG1
	case '[':
		s.beginCSI()
	case ']':
		s.beginOSC()
	case 'P', 'X', '^', '_':
		s.state = escString
	case 'c':
		s.applyRIS()
		s.state = escGround
	default:
		s.state = afterEsc(c)
	}
}

func afterEsc(
	c byte,
) int {
	if intermediate(c) {
		return escIntermediate
	}
	return escGround
}

func intermediate(
	c byte,
) bool {
	return c >= 0x20 && c <= 0x2f
}

func (s *Scanner) escanFromIntermediate(
	c byte,
) {
	if !intermediate(c) {
		s.state = escGround
	}
}

func (s *Scanner) escanFromString(
	c byte,
) {
	switch c {
	case sequence.ControlEscape:
		s.state = escEsc
	case sequence.ControlCancel, sequence.ControlSubstitute:
		s.state = escGround
	}
}

func (s *Scanner) applyRIS() {
	s.shadow.ClearScrollRegion()
	s.shadow.ResetCharsets()
	s.shadow.Synchronized = false
}

func (s *Scanner) escanFromSCS(
	c byte,
	slot int,
) {
	if intermediate(c) {
		return
	}
	s.shadow.SetCharset(slot, c)
	s.state = escGround
}

func (s *Scanner) beginCSI() {
	s.state = escCSI
	s.params = s.params[:0]
	s.private = false
}

func (s *Scanner) escanFromCSI(
	c byte,
) {
	switch {
	case c == sequence.ControlCancel || c == sequence.ControlSubstitute:
		s.state = escGround
	case c == sequence.ControlEscape:
		s.state = escEsc
	case c >= 0x40 && c <= 0x7e:
		s.finishCSI(c)
		s.state = escGround
	case c >= 0x3c && c <= 0x3f:
		s.private = true
		s.appendEscanParam(c)
	default:
		s.appendEscanParam(c)
	}
}

func (s *Scanner) appendEscanParam(
	c byte,
) {
	if len(s.params) >= maxEscanParams {
		return
	}
	s.params = append(s.params, c)
}

func (s *Scanner) finishCSI(
	final byte,
) {
	if final != 'r' || s.private {
		return
	}
	s.applyDECSTBM(string(s.params))
}

func (s *Scanner) applyDECSTBM(
	params string,
) {
	if params == "" {
		s.shadow.ClearScrollRegion()
		return
	}
	top, bottom, ok := s.parseDECSTBM(params)
	if !ok {
		return
	}
	s.shadow.ScrollTop, s.shadow.ScrollBottom, s.shadow.ScrollRegionSet = top, bottom, true
}

func (s *Scanner) parseDECSTBM(
	params string,
) (
	top int,
	bottom int,
	ok bool,
) {
	topStr, botStr, _ := strings.Cut(params, ";")
	if strings.Contains(botStr, ";") {
		return 0, 0, false
	}
	top, topOK := parseMargin(topStr, 1)
	bottom, bottomOK := parseMargin(botStr, s.height())
	return top, bottom, topOK && bottomOK && top < bottom
}

func parseMargin(
	text string,
	fallback int,
) (
	margin int,
	ok bool,
) {
	if text == "" {
		return fallback, true
	}
	margin, err := strconv.Atoi(text)
	return margin, err == nil && margin >= 1
}

func (s *Scanner) beginOSC() {
	s.state = escOSC
	s.osc = s.osc[:0]
}

func (s *Scanner) escanFromOSC(
	c byte,
) {
	switch c {
	case sequence.ControlBell:
		s.finishOSC()
		s.state = escGround
	case sequence.ControlEscape:
		s.state = escOSCEsc
	case sequence.ControlCancel, sequence.ControlSubstitute:
		s.state = escGround
	default:
		s.appendEscanOSC(c)
	}
}

func (s *Scanner) appendEscanOSC(
	c byte,
) {
	if len(s.osc) < maxEscanOSCText {
		s.osc = append(s.osc, c)
	}
}

func (s *Scanner) escanFromOSCEsc(
	c byte,
) {
	if c == '\\' {
		s.finishOSC()
		s.state = escGround
		return
	}
	s.state = escOSC
	s.escanFromOSC(c)
}

func (s *Scanner) finishOSC() {
	i := bytes.IndexByte(s.osc, ';')
	if i < 0 {
		return
	}
	code, err := strconv.Atoi(string(s.osc[:i]))
	if err != nil {
		return
	}
	text := string(s.osc[i+1:])
	switch code {
	case sequence.OSCCodeIconAndTitle:
		s.shadow.Title = text
		s.shadow.IconName = text
	case sequence.OSCCodeIcon:
		s.shadow.IconName = text
	case sequence.OSCCodeTitle:
		s.shadow.Title = text
	}
}

type Scanner struct {
	state    int
	params   []byte
	private  bool
	osc      []byte
	runeTail int
	shadow   *decmode.State
	height   func() int
}

func NewScanner(
	state *decmode.State,
	height func() int,
) *Scanner {
	return &Scanner{shadow: state, height: height}
}
