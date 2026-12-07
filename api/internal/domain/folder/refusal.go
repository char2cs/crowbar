package folder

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
)

func refusal(
	operation string,
	code problem.Code,
	message string,
) error {
	return fmt.Errorf("folder: %s: %w", operation, problem.New(code, message))
}

func invalid(
	operation string,
	message string,
) error {
	return refusal(operation, problem.InvalidArgument, message)
}

func cycle(operation string) error {
	return refusal(operation, problem.TreeCycle, cycleMessage)
}

func notContainer(operation string) error {
	return refusal(operation, problem.TreeNotAContainer, notContainerMessage)
}

func crossOwner(operation string) error {
	return refusal(operation, problem.TreeCrossContext, crossOwnerMessage)
}

func subtreeWorking(operation string) error {
	return refusal(operation, problem.TreeSubtreeWorking, subtreeWorkingMessage)
}

func nameRequired(operation string) error {
	return refusal(operation, problem.InvalidArgument, nameRequiredMessage)
}

func exists(operation string) error {
	return refusal(operation, problem.IDConflict, existsMessage)
}

func missing(operation string) error {
	return refusal(operation, problem.NotFound, missingMessage)
}

func stale(operation string) error {
	return refusal(operation, problem.InvalidArgument, staleMessage)
}

func pathHeld(operation string) error {
	return refusal(operation, problem.Conflict, pathHeldMessage)
}

func forThreadOnce(operation string) error {
	return refusal(operation, problem.Conflict, forThreadMessage)
}

func ownerOnly(operation string) error {
	return refusal(operation, problem.Forbidden, ownerOnlyMessage)
}

func notReady(operation string) error {
	return refusal(operation, problem.Conflict, notReadyMessage)
}

func keyTaken(operation string) error {
	return refusal(operation, problem.IDConflict, keyTakenMessage)
}
