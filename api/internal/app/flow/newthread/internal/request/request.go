package request

import (
	"encoding/json"
	"fmt"

	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	PendingThread = "pending"
	FailedThread  = "failed"
)

var (
	ErrNoIntent      = problem.New(problem.Conflict, "newthread: the operation stores no intent to retry")
	ErrNotPlaced     = problem.New(problem.Conflict, "newthread: the owner neither placed the thread nor returned a folder")
	ErrUnknownFolder = problem.New(problem.Conflict, "newthread: the owner returned a folder it does not own")
)

type Request struct {
	ID           string   `json:"-"`
	Space        string   `json:"-"`
	Folder       string   `json:"folder"`
	ParentThread string   `json:"parentThreadId,omitempty"`
	Prompt       string   `json:"prompt,omitempty"`
	Provider     string   `json:"provider,omitempty"`
	Surface      string   `json:"surface"`
	Footer       []Footer `json:"footer,omitempty"`
}

func Started(
	state string,
) bool {
	return state != PendingThread && state != FailedThread
}

func Of(
	op domainoperation.Operation,
) (
	req Request,
	err error,
) {
	if op.Action == nil {
		return Request{}, fmt.Errorf("newthread: retry %s: %w", op.ID, ErrNoIntent)
	}
	if err := json.Unmarshal(op.Action.Values, &req); err != nil {
		return Request{}, fmt.Errorf("newthread: retry %s: intent: %w", op.ID, err)
	}
	req.ID = op.ID
	req.Space = op.Space
	return req, nil
}
