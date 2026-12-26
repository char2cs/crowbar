package codec_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/tag"
)

type decodeFull struct {
	Name   string            `json:"name"`
	Maybe  *string           `json:"maybe"`
	Flag   *bool             `json:"flag"`
	Tags   []string          `json:"tags"`
	Inner  []encodeInner     `json:"inner"`
	Counts map[string]int    `json:"counts"`
	Labels map[string]string `json:"labels"`
	Image  []byte            `json:"image"`
	At     time.Time         `json:"at"`
	Ratio  float64           `json:"ratio"`
	Big    uint64            `json:"big"`
	Small  int8              `json:"small"`
	Loose  any               `json:"loose"`
	Fixed  [2]int            `json:"fixed"`
	encodeEmbedded
}

type decodeEmbedsPointer struct {
	*encodeInner
}

type decodeStringOption struct {
	N int `json:"n,string"`
}

type decodeDuplicate struct {
	encodeInner
	Other int `json:"count"`
}

type decodeUnmarshaler struct {
	Raw json.RawMessage `json:"raw"`
}

func TestDecodeJSON(t *testing.T) {
	text := "x"
	yes := true
	cases := []struct {
		Name string
		data string
		want decodeFull
	}{
		{Name: "empty object", data: `{}`},
		{Name: "scalars", data: `{"name":"n","ratio":1.5,"big":18446744073709551615,"small":-8}`, want: decodeFull{Name: "n", Ratio: 1.5, Big: 18446744073709551615, Small: -8}},
		{Name: "pointers", data: `{"maybe":"x","flag":true}`, want: decodeFull{Maybe: &text, Flag: &yes}},
		{Name: "lists and maps", data: `{"tags":["a","b"],"inner":[{"count":3}],"counts":{"k":2},"labels":{"a":"b"},"fixed":[1,2]}`, want: decodeFull{Tags: []string{"a", "b"}, Inner: []encodeInner{{Count: 3}}, Counts: map[string]int{"k": 2}, Labels: map[string]string{"a": "b"}, Fixed: [2]int{1, 2}}},
		{Name: "bytes", data: `{"image":"aGk="}`, want: decodeFull{Image: []byte("hi")}},
		{Name: "time", data: `{"at":"2026-01-02T03:04:05Z"}`, want: decodeFull{At: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}},
		{Name: "any values", data: `{"loose":{"a":[1,"b",null,true]}}`, want: decodeFull{Loose: map[string]any{"a": []any{1.0, "b", nil, true}}}},
		{Name: "embedded field", data: `{"shared":"s"}`, want: decodeFull{encodeEmbedded: encodeEmbedded{Shared: "s"}}},
		{Name: "keys match case insensitively", data: `{"NAME":"n"}`, want: decodeFull{Name: "n"}},
		{Name: "unknown keys ignored", data: `{"nope":1}`},
		{Name: "null leaves scalars alone", data: `{"name":null,"tags":null,"maybe":null}`},
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			requireDecodedFull(t, tc.data, tc.want)
		})
	}
}

func requireDecodedFull(
	t *testing.T,
	data string,
	want decodeFull,
) {
	t.Helper()
	var got decodeFull
	err := codec.DecodeJSON([]byte(data), &got)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("DecodeJSON() = %+v, %v; want %+v", got, err, want)
	}
}

func TestDecodeJSONKeepsExistingValuesForNull(t *testing.T) {
	got := decodeFull{Name: "keep", Tags: []string{"gone"}}
	if err := codec.DecodeJSON([]byte(`{"name":null,"tags":null}`), &got); err != nil {
		t.Fatalf("DecodeJSON() error = %v", err)
	}
	if got.Name != "keep" || got.Tags != nil {
		t.Fatalf("DecodeJSON() = %+v; want name kept and tags cleared", got)
	}
}

func TestDecodeJSONRefusesBadInput(t *testing.T) {
	var target decodeFull
	cases := []struct {
		Name   string
		data   string
		target any
	}{
		{Name: "malformed", data: `{`, target: &target},
		{Name: "empty", data: ``, target: &target},
		{Name: "trailing data", data: `{} {}`, target: &target},
		{Name: "wrong type", data: `{"name":1}`, target: &target},
		{Name: "fraction into int", data: `{"small":1.5}`, target: &target},
		{Name: "int overflow", data: `{"small":300}`, target: &target},
		{Name: "negative into unsigned", data: `{"big":-1}`, target: &target},
		{Name: "object into list", data: `{"tags":{}}`, target: &target},
		{Name: "bad base64", data: `{"image":"%"}`, target: &target},
		{Name: "bad time", data: `{"at":"yesterday"}`, target: &target},
		{Name: "not a pointer", data: `{}`, target: target},
		{Name: "nil pointer", data: `{}`, target: (*decodeFull)(nil)},
		{Name: "array overflow", data: `{"fixed":[1,2,3]}`, target: &target},
		{Name: "embedded pointer", data: `{}`, target: &decodeEmbedsPointer{}},
		{Name: "string option", data: `{"n":"1"}`, target: &decodeStringOption{}},
		{Name: "duplicate names", data: `{}`, target: &decodeDuplicate{}},
		{Name: "unmarshaler", data: `{"raw":{}}`, target: &decodeUnmarshaler{}},
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			requireDecodeRefused(t, tc.data, tc.target)
		})
	}
}

func requireDecodeRefused(
	t *testing.T,
	data string,
	target any,
) {
	t.Helper()
	err := codec.DecodeJSON([]byte(data), target)
	if !errors.Is(err, tag.ErrJSON) {
		t.Fatalf("DecodeJSON() error = %v; want ErrJSON", err)
	}
}
