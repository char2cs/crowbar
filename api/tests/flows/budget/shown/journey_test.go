package shown

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/observe"
)

const patience = 3

var errKey = errors.New("no key")

type drawnApp struct {
	elements []observe.Element
	draws    string
	refused  error
	chords   []string
	looks    int
	giveUp   context.CancelFunc
}

func (a *drawnApp) Key(
	_ context.Context,
	chord string,
) error {
	a.chords = append(a.chords, chord)
	if chord == sendChord && a.draws != "" {
		a.elements = append(a.elements, observe.Element{ID: "row", Text: a.draws})
	}
	return a.refused
}

func (a *drawnApp) Type(
	context.Context,
	string,
) error {
	return nil
}

func (a *drawnApp) Snapshot(
	context.Context,
) (
	[]observe.Element,
	error,
) {
	a.looks++
	gaveUp := a.giveUp != nil && a.looks > patience
	if gaveUp {
		a.giveUp()
	}
	return a.elements, nil
}

func journeyOn(
	app *drawnApp,
) journey {
	return journey{app: desk.Shell{Keys: app, Snapshots: app}}
}

func space() []observe.Element {
	return []observe.Element{{ID: spacePrefix + "s"}}
}

func TestSendsTimeEveryNewChatDrawnAsPreparing(t *testing.T) {
	app := &drawnApp{elements: space(), draws: "new chat " + preparing}
	samples, err := journeyOn(app).sends(context.Background(), "s")
	require.NoError(t, err)
	require.Len(t, samples, sends)
	require.Equal(t, []string{newThread, sendChord}, app.chords[:2])
}

func TestSendsMeasureNothingTheAppDoesNotDraw(t *testing.T) {
	tests := []struct {
		name    string
		app     *drawnApp
		wantErr error
	}{
		{name: "no Space row", app: &drawnApp{}, wantErr: context.Canceled},
		{name: "no new chat", app: &drawnApp{elements: space(), draws: "new chat"}, wantErr: context.Canceled},
		{name: "a key that fails", app: &drawnApp{elements: space(), refused: errKey}, wantErr: errKey},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			tc.app.giveUp = cancel
			samples, err := journeyOn(tc.app).sends(ctx, "s")
			require.ErrorIs(t, err, tc.wantErr)
			require.Empty(t, samples)
		})
	}
}
