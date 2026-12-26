package thread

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
	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/session"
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

func sceneOn(
	open session.Session,
	provider session.Provider,
) scene {
	return scene{open: open, where: session.Target{Space: "s1", Folder: "f1"}, provider: provider}
}

func TestProbeCannotPassWithoutAnEngine(t *testing.T) {
	missing := limit.Config{Binary: daemon.Binary{Path: filepath.Join(t.TempDir(), "missing")}}
	verdicts, err := NewProbe(missing, t.TempDir()).Measure(context.Background())
	require.Error(t, err)
	require.Empty(t, verdicts)
}

func TestMeasureFailsEveryRowItCannotTime(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	open := &fakeSession{answer: func(binding.Request) string { return `{}` }}
	provider, _ := providerIn(t)
	verdicts, err := measure(ctx, sceneOn(open, provider))
	require.ErrorIs(t, err, context.Canceled)
	require.Len(t, verdicts, 2)
	for _, verdict := range verdicts {
		require.Error(t, verdict.Err(), verdict.Row.Name)
	}
}
