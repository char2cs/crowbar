package orphan_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

const stampPattern = `^\d+\.\d{6}$`

func TestRecordCarriesKernelBootTime(t *testing.T) {
	dir := t.TempDir()
	record(t, dir, spawn(t, holdScript))

	_, rec := soleRecord(t, dir)
	require.Regexp(t, stampPattern, rec.Boot)
}

func TestRecordCarriesLeaderStartStamp(t *testing.T) {
	dir := t.TempDir()
	record(t, dir, spawn(t, holdScript))

	_, rec := soleRecord(t, dir)
	require.Regexp(t, stampPattern, rec.Start)
}
