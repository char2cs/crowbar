package discard_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
)

func running(folder string) func(*world) {
	return func(w *world) {
		seedSubtree(w)
		w.seed(folder, discard.Thread{ID: "t-run", Running: true})
	}
}

func busy(key string) func(*world) {
	return func(w *world) {
		w.edit(key, func(folder *discard.Folder) { folder.Busy = true })
	}
}

func TestDiscardRefusesWhileWorkingOrBusyBeforeTheRiskCheck(t *testing.T) {
	cases := []discardCase{
		{
			name:    "a working thread in a descendant",
			setup:   running(cKey),
			request: request(aKey),
			wantErr: requireIs(discard.ErrWorking),
		},
		{
			name:    "a working thread in a kept locked descendant",
			setup:   running(lockedKey),
			request: request(aKey),
			wantErr: requireIs(discard.ErrWorking),
		},
		{
			name:    "a busy descendant",
			setup:   busy(bKey),
			request: request(aKey),
			wantErr: requireType[discard.BusyError],
		},
		{
			name: "working wins over busy and busy over work at risk",
			setup: func(w *world) {
				atRisk(w)
				busy(bKey)(w)
				w.seed(aKey, discard.Thread{ID: "t-run", Running: true})
			},
			request: request(aKey),
			wantErr: requireIs(discard.ErrWorking),
		},
		{
			name:    "busy wins over work at risk",
			setup:   func(w *world) { atRisk(w); busy(bKey)(w) },
			request: request(aKey),
			wantErr: requireType[discard.BusyError],
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
