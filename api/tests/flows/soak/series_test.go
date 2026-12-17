package soak_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/soak"
)

func TestSeriesAfter(t *testing.T) {
	series := soak.Series{{At: time.Second}, {At: 2 * time.Second}, {At: 3 * time.Second}}

	assert.Equal(t, soak.Series{{At: 2 * time.Second}, {At: 3 * time.Second}}, series.After(2*time.Second))
	assert.Empty(t, series.After(time.Hour))
}

func TestSeriesWriteCSV(t *testing.T) {
	series := soak.Series{{At: 1500 * time.Millisecond, PID: 7, RSSKiB: 2048, Goroutines: 90, ExpiredLeases: 1, DeadLetters: 2}}
	var out bytes.Buffer

	require.NoError(t, series.WriteCSV(&out))

	assert.Equal(t, "at_ms,pid,rss_kib,goroutines,expired_leases,dead_letters\n1500,7,2048,90,1,2\n", out.String())
}
