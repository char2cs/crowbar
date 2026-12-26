package decmode

import "testing"

func TestShadowStateSetCharset(t *testing.T) {
	tests := []struct {
		name   string
		slot   int
		want   byte
		wantG0 byte
		wantG1 byte
	}{
		{name: "g0", slot: CharsetSlotG0, want: '0', wantG0: '0', wantG1: CharsetASCII},
		{name: "g1", slot: CharsetSlotG1, want: 'A', wantG0: CharsetASCII, wantG1: 'A'},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := New()
			s.SetCharset(tt.slot, tt.want)
			assertCharsets(t, &s, tt.wantG0, tt.wantG1)
		})
	}
}

func assertCharsets(
	t *testing.T,
	s *State,
	wantG0 byte,
	wantG1 byte,
) {
	t.Helper()
	if s.G0 != wantG0 || s.G1 != wantG1 {
		t.Fatalf("g0=%q g1=%q, want %q %q", s.G0, s.G1, wantG0, wantG1)
	}
}

func TestShadowStateModes(t *testing.T) {
	tests := []struct {
		name  string
		mode  int
		apply func(*State, int)
		want  modeObservation
	}{
		{name: "untracked enable ignored", mode: 9999, apply: (*State).EnableMode},
		{name: "untracked disable ignored", mode: 9999, apply: (*State).DisableMode},
		{name: "tracked enable", mode: DecModeMouseNormal, apply: (*State).EnableMode, want: modeObservation{seen: true, on: true}},
		{name: "tracked disable", mode: DecModeMouseNormal, apply: (*State).DisableMode, want: modeObservation{seen: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := New()
			tt.apply(&s, tt.mode)
			on, seen := s.Modes[tt.mode]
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
	s := New()
	s.EnableMode(DecModeAutowrap)
	s.AltScreen = true
	s.KeypadApplication = true
	s.ScrollRegionSet, s.ScrollTop, s.ScrollBottom = true, 2, 5
	s.SetCharset(CharsetSlotG0, '0')
	s.ResetTransientModes()
	modesCleared := len(s.Modes) == 0
	screenReset := !s.AltScreen && !s.KeypadApplication
	regionReset := !s.ScrollRegionSet && s.G0 == CharsetASCII
	cleared := modesCleared && screenReset
	if !cleared || !regionReset {
		t.Fatalf("transient state survived reset: %+v", s)
	}
}

func TestShadowStateDefaultColors(t *testing.T) {
	s := New()
	s.SetDefaultColor(ColorSlotBackground, nil)
	if !s.BgSet {
		t.Fatal("background not marked set")
	}
	s.ClearDefaultColor(ColorSlotBackground)
	if s.BgSet || s.Bg != nil {
		t.Fatal("background not cleared")
	}
}
