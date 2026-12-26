package runner

import (
	"maps"

	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

type Book struct {
	live     Started
	hasLive  bool
	launches map[string]Started
	lastExit Exit
	hasExit  bool
}

func (b Book) Clone() Book {
	b.launches = maps.Clone(b.launches)
	return b
}

func (b Book) Live() (
	Started,
	bool,
) {
	return b.live, b.hasLive
}

func (b Book) LastExit() (
	Exit,
	bool,
) {
	return b.lastExit, b.hasExit
}

func (b Book) LastLaunch(provider string) Started { return b.launches[provider] }

func (b *Book) Start(r ledgerrow.Row) {
	body, err := ledgerrow.DecodeBody[Started](r)
	if err != nil {
		return
	}
	b.live, b.hasLive = body, true
	if b.launches == nil {
		b.launches = map[string]Started{}
	}
	b.launches[body.Provider] = body
}

func (b *Book) Exit(r ledgerrow.Row) (
	runnerID string,
	ok bool,
) {
	body, err := ledgerrow.DecodeBody[Exited](r)
	if err != nil {
		return "", false
	}
	if b.hasLive && b.live.RunnerID == body.RunnerID {
		b.live, b.hasLive = Started{}, false
	}
	b.lastExit = Exit{RunnerID: body.RunnerID, Reason: body.Reason, ExitCode: body.ExitCode, At: r.At}
	b.hasExit = true
	return body.RunnerID, true
}
