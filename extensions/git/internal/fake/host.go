package fake

import (
	"path/filepath"
	"time"
)

const (
	allocatedDir = "allocated"
	homeDir      = "home"
)

type Host struct {
	Clock       *Clock
	Faults      *Faults
	Storage     *Storage
	Folders     *Folders
	Decorations *Decorations
	Constraints *Constraints
	Operations  *Operations
	Threads     *Threads
	Calls       *Calls
	Scripted    *Scripted
	Exec        *Exec
	Fs          *Fs
	Net         *Net
	Log         *Log
	Events      *Events
	Settings    *Settings
	Migration   *Migration
}

func NewHost(root string) *Host {
	faults := NewFaults()
	clock := NewClock(time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC))
	folders := NewFolders(faults, filepath.Join(root, allocatedDir))
	return &Host{
		Clock:       clock,
		Faults:      faults,
		Storage:     NewStorage(faults),
		Folders:     folders,
		Decorations: NewDecorations(faults),
		Constraints: NewConstraints(faults),
		Operations:  NewOperations(faults),
		Threads:     NewThreads(faults, folders),
		Calls:       NewCalls(faults, clock),
		Scripted:    NewScripted(faults),
		Exec:        NewExec(faults, filepath.Join(root, homeDir)),
		Fs:          NewFs(faults, clock),
		Net:         NewNet(faults),
		Log:         NewLog(),
		Events:      NewEvents(faults),
		Settings:    NewSettings(),
		Migration:   NewMigration(faults),
	}
}
