package row

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	cycleMessage          = "A row can't be moved inside itself"
	notContainerMessage   = "That row can't hold this one"
	crossOwnerMessage     = "This row can't be moved there."
	subtreeWorkingMessage = "A chat in here is still working; stop it first"
	nameRequiredMessage   = "A folder needs a name"
	existsMessage         = "the row is already placed"
	missingMessage        = "no such row"
	staleMessage          = "stale"
	pathHeldMessage       = "a folder that holds threads keeps its path"
	forThreadMessage      = "for-thread is written once"
	ownerOnlyMessage      = "only its owner changes this row"
	notReadyMessage       = "only a ready folder is detached when its path is gone"
	keyTakenMessage       = "the owner already has a folder with this key"
	fixedMessage          = "This row is fixed; it can't be renamed or moved."
	removingMessage       = "This row is being removed."
	arrivedMessage        = "A chat arrived in this row while it was being removed; remove it again."
)

func Refuse(
	operation string,
	code problem.Code,
	message string,
) error {
	return fmt.Errorf("folder: %s: %w", operation, problem.New(code, message))
}

func Invalid(
	operation string,
	message string,
) error {
	return Refuse(operation, problem.InvalidArgument, message)
}

func Cycle(operation string) error {
	return Refuse(operation, problem.TreeCycle, cycleMessage)
}

func NotContainer(operation string) error {
	return Refuse(operation, problem.TreeNotAContainer, notContainerMessage)
}

func CrossOwner(operation string) error {
	return Refuse(operation, problem.TreeCrossContext, crossOwnerMessage)
}

func SubtreeWorking(operation string) error {
	return Refuse(operation, problem.TreeSubtreeWorking, subtreeWorkingMessage)
}

func NameRequired(operation string) error {
	return Refuse(operation, problem.InvalidArgument, nameRequiredMessage)
}

func Exists(operation string) error {
	return Refuse(operation, problem.IDConflict, existsMessage)
}

func Missing(operation string) error {
	return Refuse(operation, problem.NotFound, missingMessage)
}

func Stale(operation string) error {
	return Refuse(operation, problem.InvalidArgument, staleMessage)
}

func PathHeld(operation string) error {
	return Refuse(operation, problem.Conflict, pathHeldMessage)
}

func ForThreadOnce(operation string) error {
	return Refuse(operation, problem.Conflict, forThreadMessage)
}

func OwnerOnly(operation string) error {
	return Refuse(operation, problem.Forbidden, ownerOnlyMessage)
}

func NotReady(operation string) error {
	return Refuse(operation, problem.Conflict, notReadyMessage)
}

func KeyTaken(operation string) error {
	return Refuse(operation, problem.IDConflict, keyTakenMessage)
}

func Fixed(
	operation string,
) error {
	return Refuse(operation, problem.Forbidden, fixedMessage)
}

func Removing(
	operation string,
) error {
	return Refuse(operation, problem.Conflict, removingMessage)
}

func Arrived(
	operation string,
) error {
	return Refuse(operation, problem.Conflict, arrivedMessage)
}
