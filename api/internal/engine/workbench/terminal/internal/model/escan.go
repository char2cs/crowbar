package model

import (
	"bytes"
	"strconv"
	"strings"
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
)

const (
	oscCodeIconAndTitle = 0
	oscCodeIcon         = 1
	oscCodeTitle        = 2
)

const (
	controlCancel     = 0x18
	controlSubstitute = 0x1a
	controlEscape     = 0x1b
	controlBell       = 0x07
	controlShiftOut   = 0x0e
	controlShiftIn    = 0x0f
)

func (m *vtModel) scanCharsetAndRegion(
	p []byte,
) {
	for _, c := range p {
		m.escanStep(c)
	}
}

func (m *vtModel) resetEscan() {
	m.escanState = escGround
	m.escanParams = m.escanParams[:0]
	m.escanPrivate = false
	m.escanOSC = m.escanOSC[:0]
}

func (m *vtModel) escanStep(
	c byte,
) {
	switch m.escanState {
	case escGround:
		m.escanFromGround(c)
	case escEsc:
		m.escanFromEsc(c)
	case escSCSG0:
		m.escanFromSCS(c, charsetSlotG0)
	case escSCSG1:
		m.escanFromSCS(c, charsetSlotG1)
	case escCSI:
		m.escanFromCSI(c)
	case escOSC:
		m.escanFromOSC(c)
	default:
		m.escanFromOSCEsc(c)
	}
}

func (m *vtModel) escanFromGround(
	c byte,
) {
	switch c {
	case controlShiftOut:
		m.shadow.glLock = 1
	case controlShiftIn:
		m.shadow.glLock = 0
	case controlEscape:
		m.escanState = escEsc
	}
}

func (m *vtModel) escanFromEsc(
	c byte,
) {
	switch c {
	case '(':
		m.escanState = escSCSG0
	case ')':
		m.escanState = escSCSG1
	case '[':
		m.beginCSI()
	case ']':
		m.beginOSC()
	case 'c':
		m.applyRIS()
		m.escanState = escGround
	default:
		m.escanState = escGround
	}
}

func (m *vtModel) applyRIS() {
	m.shadow.clearScrollRegion()
	m.shadow.resetCharsets()
}

func (m *vtModel) escanFromSCS(
	c byte,
	slot int,
) {
	if c >= 0x20 && c <= 0x2f {
		return
	}
	m.shadow.setCharset(slot, c)
	m.escanState = escGround
}

func (m *vtModel) beginCSI() {
	m.escanState = escCSI
	m.escanParams = m.escanParams[:0]
	m.escanPrivate = false
}

func (m *vtModel) escanFromCSI(
	c byte,
) {
	switch {
	case c == controlCancel || c == controlSubstitute:
		m.escanState = escGround
	case c == controlEscape:
		m.escanState = escEsc
	case c >= 0x40 && c <= 0x7e:
		m.finishCSI(c)
		m.escanState = escGround
	case c >= 0x3c && c <= 0x3f:
		m.escanPrivate = true
		m.appendEscanParam(c)
	default:
		m.appendEscanParam(c)
	}
}

func (m *vtModel) appendEscanParam(
	c byte,
) {
	if len(m.escanParams) >= maxEscanParams {
		return
	}
	m.escanParams = append(m.escanParams, c)
}

func (m *vtModel) finishCSI(
	final byte,
) {
	if final != 'r' || m.escanPrivate {
		return
	}
	m.applyDECSTBM(string(m.escanParams))
}

func (m *vtModel) applyDECSTBM(
	params string,
) {
	if params == "" {
		m.shadow.clearScrollRegion()
		return
	}
	top, bottom, ok := m.parseDECSTBM(params)
	if !ok {
		return
	}
	m.shadow.scrollTop, m.shadow.scrollBottom, m.shadow.scrollRegionSet = top, bottom, true
}

func (m *vtModel) parseDECSTBM(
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
	bottom, bottomOK := parseMargin(botStr, m.emu.Height())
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

func (m *vtModel) beginOSC() {
	m.escanState = escOSC
	m.escanOSC = m.escanOSC[:0]
}

func (m *vtModel) escanFromOSC(
	c byte,
) {
	switch c {
	case controlBell:
		m.finishOSC()
		m.escanState = escGround
	case controlEscape:
		m.escanState = escOSCEsc
	case controlCancel, controlSubstitute:
		m.escanState = escGround
	default:
		m.appendEscanOSC(c)
	}
}

func (m *vtModel) appendEscanOSC(
	c byte,
) {
	if len(m.escanOSC) < maxEscanOSCText {
		m.escanOSC = append(m.escanOSC, c)
	}
}

func (m *vtModel) escanFromOSCEsc(
	c byte,
) {
	if c == '\\' {
		m.finishOSC()
		m.escanState = escGround
		return
	}
	m.escanState = escOSC
	m.escanFromOSC(c)
}

func (m *vtModel) finishOSC() {
	i := bytes.IndexByte(m.escanOSC, ';')
	if i < 0 {
		return
	}
	code, err := strconv.Atoi(string(m.escanOSC[:i]))
	if err != nil {
		return
	}
	text := string(m.escanOSC[i+1:])
	switch code {
	case oscCodeIconAndTitle:
		m.shadow.title = text
		m.shadow.iconName = text
	case oscCodeIcon:
		m.shadow.iconName = text
	case oscCodeTitle:
		m.shadow.title = text
	}
}
