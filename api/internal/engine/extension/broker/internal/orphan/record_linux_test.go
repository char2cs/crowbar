package orphan_test

import (
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const startTimeIndex = 19

func TestRecordCarriesKernelBootID(t *testing.T) {
	want, err := os.ReadFile("/proc/sys/kernel/random/boot_id")
	require.NoError(t, err)
	dir := t.TempDir()
	record(t, dir, spawn(t, holdScript))

	_, rec := soleRecord(t, dir)
	require.Equal(t, strings.TrimSpace(string(want)), rec.Boot)
}

func TestRecordCarriesLeaderStartTime(t *testing.T) {
	dir := t.TempDir()
	record(t, dir, spawn(t, holdScript))

	_, rec := soleRecord(t, dir)
	data, err := os.ReadFile("/proc/" + strconv.Itoa(rec.Group) + "/stat")
	require.NoError(t, err)
	text := string(data)
	fields := strings.Fields(text[strings.LastIndex(text, ")")+1:])
	require.Equal(t, fields[startTimeIndex], rec.Start)
}
