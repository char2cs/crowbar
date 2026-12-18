package operation

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/owned/internal/lease"
)

type ledgerFake struct {
	live map[lease.Handle]struct{}
}

func newLedger() (ledger *ledgerFake) {
	return &ledgerFake{live: map[lease.Handle]struct{}{}}
}

func (ledger *ledgerFake) Track(handle lease.Handle) {
	ledger.live[handle] = struct{}{}
}

func (ledger *ledgerFake) Forget(handle lease.Handle) {
	delete(ledger.live, handle)
}

func (ledger *ledgerFake) Held() (held bool) {
	return len(ledger.live) > 0
}

func (ledger *ledgerFake) ReleaseAll(ctx context.Context) (err error) {
	for handle := range ledger.live {
		err = errors.Join(err, handle.Release(ctx))
	}
	clear(ledger.live)
	return err
}
