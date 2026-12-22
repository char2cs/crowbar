package swaplaunch

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swaplaunch/handoff"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/step"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type Deps struct {
	Providers   supplier.Providers
	Descriptors supplier.Descriptors
	Store       ledgerport.Ledger
	Clear       func(ctx context.Context, hold lease.Hold, threadID string) (retry bool, err error)
	HandoffOf   func(ctx context.Context, threadID, providerID, sessionID string) (handover handoff.Conversation, err error)
	Displace    func(ctx context.Context, hold lease.Hold, threadID string) (retry bool, err error)
	Start       func(ctx context.Context, threadID, providerID string, in step.Input) (string, error)
	PlanLaunch  func(st ledger.State, d *spawn.AliasDescriptor) (delivery.SessionLaunch, error)
}
