package structure

import (
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Mover struct {
	folders    MoveFolders
	places     MovePlaces
	threads    MoveThreads
	spaces     MoveSpaces
	extensions MoveExtensions
	working    domainfolder.Working
}

func NewMover(
	folders MoveFolders,
	places MovePlaces,
	threads MoveThreads,
	spaces MoveSpaces,
	extensions MoveExtensions,
	working domainfolder.Working,
) *Mover {
	return &Mover{
		folders:    folders,
		places:     places,
		threads:    threads,
		spaces:     spaces,
		extensions: extensions,
		working:    working,
	}
}
