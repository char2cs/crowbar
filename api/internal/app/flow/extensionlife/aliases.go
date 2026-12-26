package extensionlife

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/apply"
	reconcilerport "github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/reconciler/port"
	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/record"
)

type (
	CommandPackages = apply.CommandPackages
	CommandPower    = apply.CommandPower
	CommandSecrets  = record.CommandSecrets
	CommandSettings = record.CommandSettings
	CommandStorage  = record.CommandStorage
	ReconcilePower  = reconcilerport.ReconcilePower
	ReconcileSweep  = reconcilerport.ReconcileSweep
)
