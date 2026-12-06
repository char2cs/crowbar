package partition

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func filled(
	keys []Key,
) *lanes[int] {
	l := newLanes[int]()
	for i, key := range keys {
		l.add(key, i)
	}
	return l
}

func drainStarts(
	l *lanes[int],
) (
	got []Key,
) {
	for {
		key, ok := l.nextStart()
		if !ok {
			return got
		}
		got = append(got, key)
	}
}

func TestLanesKeepOneStartPerActiveKey(t *testing.T) {
	a := Key{Subscriber: "git", Target: "a"}
	b := Key{Subscriber: "git", Target: "b"}
	tests := []struct {
		name       string
		add        []Key
		wantStarts []Key
	}{
		{name: "same key once", add: []Key{a, a, a}, wantStarts: []Key{a}},
		{name: "distinct keys in order", add: []Key{b, a, b}, wantStarts: []Key{b, a}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.wantStarts, drainStarts(filled(tt.add)))
		})
	}
}

func TestLanesTakeInOrderThenRelease(t *testing.T) {
	key := Key{Subscriber: "git", Target: "a"}
	l := newLanes[int]()
	l.add(key, 1)
	l.add(key, 2)

	first, ok := l.take(key)
	require.True(t, ok)
	second, ok := l.take(key)
	require.True(t, ok)
	_, ok = l.take(key)
	require.False(t, ok)
	require.Equal(t, []int{1, 2}, []int{first, second})

	l.add(key, 3)
	started, ok := l.nextStart()
	require.True(t, ok)
	require.Equal(t, key, started)
}
