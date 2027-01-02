package codec_test

import (
	"encoding/json"
	"errors"
	"net"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/tag"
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
		Name  string
		value any
		want  string
	}{
		{Name: "nil", value: nil, want: `null`},
		{Name: "string escapes", value: "a\"b\\c\n\r\t\x01<>&\u2028", want: `"a\"b\\c\n\r\t\u0001\u003c\u003e\u0026\u2028"`},
		{Name: "unicode kept", value: "héllo ✓", want: `"héllo ✓"`},
		{Name: "invalid utf8", value: "a\xffb", want: `"a\ufffdb"`},
		{Name: "ints", value: []int{-1, 0, 7}, want: `[-1,0,7]`},
		{Name: "floats", value: []float64{0.5, 1e21, 1e-7, 0, 3}, want: `[0.5,1e+21,1e-07,0,3]`},
		{Name: "nil slice is null", value: []string(nil), want: `null`},
		{Name: "empty slice", value: []string{}, want: `[]`},
		{Name: "bytes are base64", value: []byte("hi"), want: `"aGk="`},
		{Name: "map keys sorted", value: map[string]int{"b": 2, "a": 1}, want: `{"a":1,"b":2}`},
		{Name: "nil map is null", value: map[string]int(nil), want: `null`},
		{Name: "any map", value: map[string]any{"hits": []string{"x"}, "truncated": false}, want: `{"hits":["x"],"truncated":false}`},
		{Name: "pointer", value: &text, want: `"x"`},
		{Name: "nil pointer", value: (*string)(nil), want: `null`},
		{Name: "time", value: time.Date(2026, 1, 2, 3, 4, 5, 6, time.UTC), want: `"2026-01-02T03:04:05.000000006Z"`},
		{
			Name:  "struct",
			value: encodeShape{encodeEmbedded: encodeEmbedded{Shared: "s"}, Name: "n", Skip: "no", Flag: &yes, Inner: []encodeInner{{Count: 2}}, Counts: map[string]int{"k": 1}, Loose: 4.5},
			want:  `{"shared":"s","name":"n","maybe":null,"flag":true,"tags":null,"inner":[{"count":2}],"counts":{"k":1},"labels":null,"image":null,"at":"0001-01-01T00:00:00Z","ratio":0,"big":0,"loose":4.5}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			requireEncoded(t, tc.value, tc.want)
		})
	}
}

func TestEncodeJSONRefusesWhatJSONCannotHold(t *testing.T) {
	cases := []struct {
		Name  string
		value any
	}{
		{Name: "channel", value: make(chan int)},
		{Name: "function", value: func() {}},
		{Name: "non string map key", value: map[int]string{1: "a"}},
		{Name: "not a number", value: nan()},
		{Name: "embedded pointer", value: decodeEmbedsPointer{encodeInner: &encodeInner{}}},
		{Name: "string option", value: decodeStringOption{N: 1}},
		{Name: "duplicate names", value: decodeDuplicate{}},
		{Name: "marshaler", value: decodeUnmarshaler{Raw: json.RawMessage(`{}`)}},
		{Name: "text marshaler", value: []net.IP{net.IPv4(1, 2, 3, 4)}},
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			requireEncodeRefused(t, tc.value)
		})
	}
}

func requireEncodeRefused(
	t *testing.T,
	value any,
) {
	t.Helper()
	_, err := codec.EncodeJSON(value)
	if !errors.Is(err, tag.ErrJSON) {
		t.Fatalf("EncodeJSON() error = %v; want ErrJSON", err)
	}
}

func nan() float64 {
	zero := 0.0
	return zero / zero
}

func requireEncoded(
	t *testing.T,
	value any,
	want string,
) {
	t.Helper()
	got, err := codec.EncodeJSON(value)
	if err != nil || string(got) != want {
		t.Fatalf("EncodeJSON() = %s, %v; want %s", got, err, want)
	}
}

func TestEncodeJSONSizesTheAnswerOnceForALongText(t *testing.T) {
	text := strings.Repeat("a \"quoted\" line\n", 1<<16)

	encoded, err := codec.EncodeJSON(map[string]string{"text": text})
	if err != nil {
		t.Fatal(err)
	}

	const envelope = len(`{"text":""}`)
	want := envelope + len(text) + 3<<16
	if len(encoded) != want {
		t.Fatalf("encoded %d bytes, want %d", len(encoded), want)
	}
	if spare := cap(encoded) - len(encoded); spare > len(text)/16 {
		t.Fatalf("the answer holds %d unused bytes", spare)
	}
}

func TestRegression_EncodeJSONTextHoldsALargeAnswerOnce(t *testing.T) {
	large := strings.Repeat("a", 2<<20)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)

	text, err := codec.EncodeJSONText(large)

	runtime.ReadMemStats(&after)
	if err != nil || text != `"`+large+`"` {
		t.Fatalf("the text has %d bytes: %v", len(text), err)
	}
	if spent := after.TotalAlloc - before.TotalAlloc; spent > 3<<20 {
		t.Fatalf("an answer of 2 MB took %d bytes", spent)
	}
}
