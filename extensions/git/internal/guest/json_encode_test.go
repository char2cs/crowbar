package guest_test

import (
	"encoding/json"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type encodeInner struct {
	Count int `json:"count"`
}

type encodeEmbedded struct {
	Shared string `json:"shared"`
}

type encodeShape struct {
	encodeEmbedded
	Name   string            `json:"name"`
	Skip   string            `json:"-"`
	Maybe  *string           `json:"maybe"`
	Flag   *bool             `json:"flag,omitempty"`
	Tags   []string          `json:"tags"`
	Inner  []encodeInner     `json:"inner"`
	Counts map[string]int    `json:"counts"`
	Labels map[string]string `json:"labels"`
	Image  []byte            `json:"image"`
	At     time.Time         `json:"at"`
	Ratio  float64           `json:"ratio"`
	Big    uint64            `json:"big"`
	Loose  any               `json:"loose"`
}

func TestEncodeJSON(t *testing.T) {
	text := "x"
	yes := true
	cases := []struct {
		name  string
		value any
		want  string
	}{
		{name: "nil", value: nil, want: `null`},
		{name: "string escapes", value: "a\"b\\c\n\r\t\x01<>&\u2028", want: `"a\"b\\c\n\r\t\u0001\u003c\u003e\u0026\u2028"`},
		{name: "unicode kept", value: "héllo ✓", want: `"héllo ✓"`},
		{name: "invalid utf8", value: "a\xffb", want: `"a\ufffdb"`},
		{name: "ints", value: []int{-1, 0, 7}, want: `[-1,0,7]`},
		{name: "floats", value: []float64{0.5, 1e21, 1e-7, 0, 3}, want: `[0.5,1e+21,1e-07,0,3]`},
		{name: "nil slice is null", value: []string(nil), want: `null`},
		{name: "empty slice", value: []string{}, want: `[]`},
		{name: "bytes are base64", value: []byte("hi"), want: `"aGk="`},
		{name: "map keys sorted", value: map[string]int{"b": 2, "a": 1}, want: `{"a":1,"b":2}`},
		{name: "nil map is null", value: map[string]int(nil), want: `null`},
		{name: "any map", value: map[string]any{"hits": []string{"x"}, "truncated": false}, want: `{"hits":["x"],"truncated":false}`},
		{name: "pointer", value: &text, want: `"x"`},
		{name: "nil pointer", value: (*string)(nil), want: `null`},
		{name: "time", value: time.Date(2026, 1, 2, 3, 4, 5, 6, time.UTC), want: `"2026-01-02T03:04:05.000000006Z"`},
		{
			name:  "struct",
			value: encodeShape{encodeEmbedded: encodeEmbedded{Shared: "s"}, Name: "n", Skip: "no", Flag: &yes, Inner: []encodeInner{{Count: 2}}, Counts: map[string]int{"k": 1}, Loose: 4.5},
			want:  `{"shared":"s","name":"n","maybe":null,"flag":true,"tags":null,"inner":[{"count":2}],"counts":{"k":1},"labels":null,"image":null,"at":"0001-01-01T00:00:00Z","ratio":0,"big":0,"loose":4.5}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireEncoded(t, tc.value, tc.want)
		})
	}
}

func requireEncoded(
	t *testing.T,
	value any,
	want string,
) {
	t.Helper()
	got, err := guest.EncodeJSON(value)
	if err != nil || string(got) != want {
		t.Fatalf("EncodeJSON() = %s, %v; want %s", got, err, want)
	}
}

func TestEncodeJSONRefusesWhatJSONCannotHold(t *testing.T) {
	cases := []struct {
		name  string
		value any
	}{
		{name: "channel", value: make(chan int)},
		{name: "function", value: func() {}},
		{name: "non string map key", value: map[int]string{1: "a"}},
		{name: "not a number", value: nan()},
		{name: "embedded pointer", value: decodeEmbedsPointer{encodeInner: &encodeInner{}}},
		{name: "string option", value: decodeStringOption{N: 1}},
		{name: "duplicate names", value: decodeDuplicate{}},
		{name: "marshaler", value: decodeUnmarshaler{Raw: json.RawMessage(`{}`)}},
		{name: "text marshaler", value: []net.IP{net.IPv4(1, 2, 3, 4)}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireEncodeRefused(t, tc.value)
		})
	}
}

func requireEncodeRefused(
	t *testing.T,
	value any,
) {
	t.Helper()
	_, err := guest.EncodeJSON(value)
	if !errors.Is(err, guest.ErrJSON) {
		t.Fatalf("EncodeJSON() error = %v; want ErrJSON", err)
	}
}

func nan() float64 {
	zero := 0.0
	return zero / zero
}
