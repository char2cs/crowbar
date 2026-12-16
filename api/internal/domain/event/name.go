package event

import "slices"

type Name string

const (
	SpaceOpened        Name = "space.opened"
	SpaceClosed        Name = "space.closed"
	FolderCreated      Name = "folder.created"
	FolderChanged      Name = "folder.changed"
	FolderDeleted      Name = "folder.deleted"
	ThreadCreated      Name = "thread.created"
	ThreadChanged      Name = "thread.changed"
	ThreadMoved        Name = "thread.moved"
	ThreadOpened       Name = "thread.opened"
	ThreadDeleted      Name = "thread.deleted"
	ThreadMoveDue      Name = "thread.move-due"
	FsChanged          Name = "fs.changed"
	SettingChanged     Name = "setting.changed"
	ExtensionChanged   Name = "extension.changed"
	ExtensionActivated Name = "extension.activated"
	PermissionGranted  Name = "permission.granted"
	OperationChanged   Name = "operation.changed"
	OperationLapsed    Name = "operation.lapsed"
	DecorationsChanged Name = "decorations.changed"
	SlotChanged        Name = "slot.changed"
	Timer              Name = "timer"
	Resync             Name = "resync"
)

func (n Name) String() string { return string(n) }

func (n Name) IsSignal() bool {
	return slices.Contains([]Name{FsChanged, DecorationsChanged, SlotChanged, Timer}, n)
}
