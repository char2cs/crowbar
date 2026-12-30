package extensionlife

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/apply"
	queueport "github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/queue/port"
	reconcilerport "github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/reconciler/port"
	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/record"
)

type Deps struct {
	Packages apply.CommandPackages
	Power    apply.CommandPower
	Chats    apply.CommandChats
	Spaces   apply.CommandSpaces
	Folders  apply.CommandFolders
	Settings record.CommandSettings
	Storage  record.CommandStorage
	Secrets  record.CommandSecrets
	Files    queueport.QueueFiles
	Settler  queueport.QueueSettler
	Records  queueport.QueueRecords
	Failures queueport.QueueFailures
	Changes  queueport.QueueChanges
	Sweep    reconcilerport.ReconcileSweep
	Events   reconcilerport.ReconcileDrain
	Listing  reconcilerport.ReconcileRecords
}
