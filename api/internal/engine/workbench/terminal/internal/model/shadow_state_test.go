package model

import "testing"

func TestShadowStateSetCharset(t *testing.T) {
	tests := []struct {
		name   string
		slot   int
		want   byte
		wantG0 byte
		wantG1 byte
	}{
		{name: "g0", slot: charsetSlotG0, want: '0', wantG0: '0', wantG1: charsetASCII},
		{name: "g1", slot: charsetSlotG1, want: 'A', wantG0: charsetASCII, wantG1: 'A'},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newShadowState()
			s.setCharset(tt.slot, tt.want)
			assertCharsets(t, &s, tt.wantG0, tt.wantG1)
		})
	}
}

func assertCharsets(
	t *testing.T,
	s *shadowState,
	wantG0 byte,
	wantG1 byte,
) {
	t.Helper()
	if s.g0 != wantG0 || s.g1 != wantG1 {
		t.Fatalf("g0=%q g1=%q, want %q %q", s.g0, s.g1, wantG0, wantG1)
	}
}

func TestShadowStateModes(t *testing.T) {
	tests := []struct {
		name  string
		mode  int
		apply func(*shadowState, int)
		want  modeObservation
	}{
		{name: "untracked enable ignored", mode: 9999, apply: (*shadowState).enableMode},
		{name: "untracked disable ignored", mode: 9999, apply: (*shadowState).disableMode},
		{name: "tracked enable", mode: decModeMouseNormal, apply: (*shadowState).enableMode, want: modeObservation{seen: true, on: true}},
		{name: "tracked disable", mode: decModeMouseNormal, apply: (*shadowState).disableMode, want: modeObservation{seen: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newShadowState()
			tt.apply(&s, tt.mode)
			on, seen := s.modes[tt.mode]
			assertModeState(t, modeObservation{seen: seen, on: on}, tt.want)
		})
	}
}

type modeObservation struct {
	seen bool
	on   bool
}

func assertModeState(
	t *testing.T,
	got modeObservation,
	want modeObservation,
) {
	t.Helper()
	if got != want {
		t.Fatalf("observation = %+v, want %+v", got, want)
	}
}

func TestShadowStateResetTransientModes(t *testing.T) {
	s := newShadowState()
	s.enableMode(decModeAutowrap)
	s.altScreen = true
	s.keypadApplication = true
	s.scrollRegionSet, s.scrollTop, s.scrollBottom = true, 2, 5
	s.setCharset(charsetSlotG0, '0')
	s.resetTransientModes()
	modesCleared := len(s.modes) == 0
	screenReset := !s.altScreen && !s.keypadApplication
	regionReset := !s.scrollRegionSet && s.g0 == charsetASCII
	cleared := modesCleared && screenReset
	if !cleared || !regionReset {
		t.Fatalf("transient state survived reset: %+v", s)
	}
}

func TestShadowStateDefaultColors(t *testing.T) {
	s := newShadowState()
	s.setDefaultColor(colorSlotBackground, nil)
	if !s.bgSet {
		t.Fatal("background not marked set")
	}
	s.clearDefaultColor(colorSlotBackground)
	if s.bgSet || s.bg != nil {
		t.Fatal("background not cleared")
	}
}
