package process

import (
	"context"
	"errors"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
)

var errNoStream = errors.New("no stream")

type fakeSession struct {
	answer   func(binding.Request) string
	asked    []string
	resident int64
}

func (f *fakeSession) Call(
	_ context.Context,
	request binding.Request,
) (
	client.Response,
	error,
) {
	f.asked = append(f.asked, strings.TrimSpace(request.Method+" "+request.Path+" "+string(request.Body)))
	return client.Response{Status: http.StatusOK, Body: []byte(`{"data":` + f.answer(request) + `}`)}, nil
}

func (f *fakeSession) Timed(
	ctx context.Context,
	request binding.Request,
) (
	time.Duration,
	error,
) {
	_, err := f.Call(ctx, request)
	return time.Millisecond, err
}

func (f *fakeSession) Watch(
	context.Context,
	string,
) (
	*client.Stream,
	error,
) {
	return nil, errNoStream
}

func (f *fakeSession) Resident(
	context.Context,
) (
	int64,
	error,
) {
	return f.resident, nil
}

func (f *fakeSession) Close(
	context.Context,
) error {
	return nil
}

func brokenConfig(
	t *testing.T,
) limit.Config {
	t.Helper()
	return limit.Config{Binary: daemon.Binary{Path: filepath.Join(t.TempDir(), "missing")}}
}

func TestProbeCannotPassWithoutAnEngine(t *testing.T) {
	probe := NewProbe(brokenConfig(t), t.TempDir())
	verdicts, err := probe.Measure(context.Background())
	require.Error(t, err)
	require.Len(t, verdicts, len(probe.Rows()))
	for _, verdict := range verdicts {
		require.Error(t, verdict.Err(), verdict.Row.Name)
	}
}
