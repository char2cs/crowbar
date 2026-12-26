package sidebar

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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

func rowsOf(
	count int,
	forThread string,
) string {
	threads := strings.Repeat(`,{"thread":"x"}`, count)
	return `{"folders":[{"id":"made","forThread":"` + forThread + `","path":"/wt","state":{"kind":"ready"}}],"threads":[{"thread":"x"}` + threads + `]}`
}

func growing(
	rows int,
) func(binding.Request) string {
	posted := ""
	return func(
		request binding.Request,
	) string {
		if request.Method != http.MethodPost {
			return rowsOf(rows, posted)
		}
		var body struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal(request.Body, &body)
		posted = body.ID
		return `{}`
	}
}

func subtitles(
	text string,
	folders ...string,
) string {
	entries := []string{}
	for _, folder := range folders {
		entries = append(entries, fmt.Sprintf(`{"targetId":%q,"surface":"row.subtitle","items":[{"data":{"segments":[{"text":%q}]}}]}`, folder, text))
	}
	return `{"entries":[` + strings.Join(entries, ",") + `]}`
}

func TestProbeCannotPassWithoutAnEngine(t *testing.T) {
	missing := limit.Config{Binary: daemon.Binary{Path: filepath.Join(t.TempDir(), "missing")}}
	probe := NewProbe(missing, t.TempDir())
	verdicts, err := probe.Measure(context.Background())
	require.Error(t, err)
	require.Len(t, verdicts, len(probe.Rows()))
	for _, verdict := range verdicts {
		require.Error(t, verdict.Err(), verdict.Row.Name)
	}
}

func TestAsBuiltAddsNothing(t *testing.T) {
	open := &fakeSession{}
	require.NoError(t, asBuilt(context.Background(), sidebar{open: open}))
	require.Empty(t, open.asked)
}
