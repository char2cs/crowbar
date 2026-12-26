package shown

import (
	"context"
	"errors"
	"slices"
	"strconv"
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
	silent   bool
	refusals int
	typed    string
	refused  error
	covered  int
	ignored  []string
	chords   []string
	looks    int
	giveUp   context.CancelFunc
}

func (a *drawnApp) Key(
	_ context.Context,
	chord string,
) error {
	a.chords = append(a.chords, chord)
	if a.covered > 0 {
		a.ignored = append(a.ignored, chord)
		return a.refused
	}
	if chord == newThread && !a.silent {
		a.elements = append(a.elements, observe.Element{ID: dialogID, Text: dialog})
	}
	if chord == sendChord && a.refusals > 0 {
		a.refusals--
		a.elements = append(a.elements, observe.Element{ID: toastPrefix + strconv.Itoa(a.refusals)})
		return a.refused
	}
	if chord == sendChord && a.draws != "" {
		a.elements = slices.DeleteFunc(a.elements, func(element observe.Element) bool { return element.ID == dialogID })
		a.elements = append(a.elements, observe.Element{ID: a.draws, Text: "# " + a.typed})
	}
	return a.refused
}

func (a *drawnApp) Type(
	_ context.Context,
	text string,
) error {
	a.typed = text
	return nil
}

func (a *drawnApp) Snapshot(
	context.Context,
) (
	[]observe.Element,
	error,
) {
	a.looks++
	a.uncover()
	gaveUp := a.giveUp != nil && a.looks > patience
	if gaveUp {
		a.giveUp()
	}
	return a.elements, nil
}

func (a *drawnApp) uncover() {
	if a.covered == 0 {
		return
	}
	a.covered--
	if a.covered == 0 {
		a.elements = space()
	}
}

func journeyOn(
	app *drawnApp,
) journey {
	return journey{app: desk.Shell{Keys: app, Snapshots: app}}
}

func space() []observe.Element {
	return []observe.Element{{ID: screenID, Text: workbench}, {ID: spacePrefix + "s"}}
}

func startingUp() []observe.Element {
	return []observe.Element{{ID: screenID, Text: "starting"}, {ID: spacePrefix + "s"}}
}

func TestSendsTimeEveryNewChatDrawnAsPreparing(t *testing.T) {
	app := &drawnApp{elements: space(), draws: panePrefix + "p1"}
	samples, err := journeyOn(app).sends(context.Background(), "s")
	require.NoError(t, err)
	require.Len(t, samples, sends)
	require.Equal(t, []string{newThread, sendChord, newThread, sendChord}, app.chords[:4])
}

func TestSendsMeasureNothingTheAppDoesNotDraw(t *testing.T) {
	tests := []struct {
		name    string
		app     *drawnApp
		wantErr error
	}{
		{name: "no Space row", app: &drawnApp{}, wantErr: context.Canceled},
		{name: "no dialog", app: &drawnApp{elements: space(), silent: true}, wantErr: context.Canceled},
		{name: "only a sidebar row", app: &drawnApp{elements: space(), draws: "tree:t"}, wantErr: context.Canceled},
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

func TestSendsPressSendAgainWhenTheAppRefusesIt(t *testing.T) {
	app := &drawnApp{elements: space(), draws: panePrefix + "p1", refusals: 2}

	samples, err := journeyOn(app).sends(context.Background(), "s")

	require.NoError(t, err)
	require.Len(t, samples, sends)
	require.Equal(t, []string{newThread, sendChord, sendChord, sendChord, newThread}, app.chords[:5])
}

func TestSendsPressNoKeyWhileTheStartupScreenCoversTheListedSpace(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	app := &drawnApp{elements: startingUp(), draws: panePrefix + "p1", covered: patience}

	samples, err := journeyOn(app).sends(ctx, "s")

	require.NoError(t, err)
	require.Len(t, samples, sends)
	require.Empty(t, app.ignored)
}
