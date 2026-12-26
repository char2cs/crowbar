package match_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/search/internal/match"
)

const benchLineBytes = 10240

func TestBuildPattern_Matches(t *testing.T) {
	tests := []struct {
		name    string
		query   string
		options match.PatternOptions
		input   string
		want    bool
	}{
		{name: "fixed string matches literally", query: "hello.world", options: match.PatternOptions{CaseSensitive: true}, input: "hello.world", want: true},
		{name: "fixed string does not match wildcard dot", query: "hello.world", options: match.PatternOptions{CaseSensitive: true}, input: "helloXworld", want: false},
		{name: "case insensitive matches upper case", query: "hello", options: match.PatternOptions{}, input: "HELLO", want: true},
		{name: "case insensitive matches mixed case", query: "hello", options: match.PatternOptions{}, input: "Hello", want: true},
		{name: "whole word matches standalone word", query: "hello", options: match.PatternOptions{CaseSensitive: true, WholeWord: true}, input: "say hello world", want: true},
		{name: "whole word rejects prefix of longer word", query: "hello", options: match.PatternOptions{CaseSensitive: true, WholeWord: true}, input: "hellofoo", want: false},
		{name: "regex matches pattern", query: `foo\d+`, options: match.PatternOptions{CaseSensitive: true, Regex: true}, input: "foo123", want: true},
		{name: "regex rejects non matching input", query: `foo\d+`, options: match.PatternOptions{CaseSensitive: true, Regex: true}, input: "foobar", want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			re, err := match.BuildPattern(tc.query, tc.options)
			require.NoError(t, err)

			assert.Equal(t, tc.want, re.MatchString(tc.input))
		})
	}
}

func TestBuildPattern_Errors(t *testing.T) {
	tests := []struct {
		name    string
		query   string
		options match.PatternOptions
	}{
		{name: "empty query", query: "", options: match.PatternOptions{CaseSensitive: true}},
		{name: "invalid regex", query: "[invalid", options: match.PatternOptions{CaseSensitive: true, Regex: true}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := match.BuildPattern(tc.query, tc.options)

			require.Error(t, err)
		})
	}
}

func TestFindMatches_Spans(t *testing.T) {
	tests := []struct {
		name  string
		query string
		line  string
		want  []match.Span
	}{
		{name: "no match returns nil", query: "xyz", line: "hello world", want: nil},
		{name: "single match", query: "world", line: "hello world", want: []match.Span{{Start: 6, End: 11}}},
		{name: "multiple matches", query: "ab", line: "ab cd ab ef ab", want: []match.Span{{Start: 0, End: 2}, {Start: 6, End: 8}, {Start: 12, End: 14}}},
		{name: "surrogate pair counts two units", query: "ab", line: "😀 ab", want: []match.Span{{Start: 3, End: 5}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			re, err := match.BuildPattern(tc.query, match.PatternOptions{CaseSensitive: true})
			require.NoError(t, err)

			assert.Equal(t, tc.want, match.FindMatches(re, tc.line))
		})
	}
}

func TestIsBinary(t *testing.T) {
	tests := []struct {
		name   string
		sample []byte
		want   bool
	}{
		{name: "null byte marks binary", sample: []byte{'a', 'b', 0x00, 'c'}, want: true},
		{name: "text without null is not binary", sample: []byte("hello world"), want: false},
		{name: "empty sample is not binary", sample: []byte{}, want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, match.IsBinary(tc.sample))
		})
	}
}

func BenchmarkFindMatches_ManyMatches(b *testing.B) {
	token := "hello"
	chunk := token + " world "
	var sb strings.Builder
	for sb.Len() < benchLineBytes {
		sb.WriteString(chunk)
	}
	line := sb.String()

	re, err := match.BuildPattern(token, match.PatternOptions{CaseSensitive: true})
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	b.ReportAllocs()
	for range b.N {
		_ = match.FindMatches(re, line)
	}
}

func BenchmarkBuildPattern(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		_, _ = match.BuildPattern("hello.world", match.PatternOptions{WholeWord: true})
	}
}
