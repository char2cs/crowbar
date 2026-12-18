package action

import (
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/access/extui"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	originPage    = "page"
	originUser    = "user"
	badBody       = "action body must be {id, values?, origin, spaceId?, folderId?, threadId?, consent?, resumeConsent?}"
	missingAction = "action id is required"
	badOrigin     = "origin %q must be page or user"
)

type actionBody struct {
	ID       string          `json:"id"`
	Values   json.RawMessage `json:"values"`
	Origin   string          `json:"origin"`
	SpaceID  string          `json:"spaceId"`
	FolderID string          `json:"folderId"`
	ThreadID string          `json:"threadId"`

	Consent       string `json:"consent"`
	ResumeConsent string `json:"resumeConsent"`
}

func (b actionBody) request(
	extension domain.ExtensionID,
) (
	req extui.ActionRequest,
	err error,
) {
	if b.ID == "" {
		return req, problem.New(problem.InvalidArgument, missingAction)
	}
	caller, err := b.caller(extension)
	if err != nil {
		return req, err
	}
	consent, err := operation.ParseDeleteConsent(b.Consent)
	if err != nil {
		return req, err
	}
	resumeConsent, err := operation.ParseDeleteConsent(b.ResumeConsent)
	if err != nil {
		return req, err
	}
	return extui.ActionRequest{
		Extension:     extension,
		Action:        b.ID,
		Values:        string(b.Values),
		Caller:        caller,
		SpaceID:       b.SpaceID,
		FolderID:      b.FolderID,
		ThreadID:      b.ThreadID,
		Consent:       consent,
		ResumeConsent: resumeConsent,
	}, nil
}

func (b actionBody) caller(
	extension domain.ExtensionID,
) (
	caller extui.Caller,
	err error,
) {
	switch b.Origin {
	case originPage:
		return extui.Caller{Kind: extui.CallerPage, Page: extension}, nil
	case originUser:
		return extui.Caller{Kind: extui.CallerDirect}, nil
	}
	return caller, problem.New(problem.InvalidArgument, fmt.Sprintf(badOrigin, b.Origin))
}

func (b actionBody) view(
	result extui.ActionResult,
) (
	view actionView,
) {
	view.Value = result.Value
	if b.Origin == originUser {
		view.Then = result.Then
	}
	return view
}
