package action

import (
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/app/model/extuiview"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

const (
	originPage    = "page"
	originUser    = "user"
	badBody       = "action body must be {id, values?, origin, spaceId?, folderId?, threadId?, held?, resumeConsent?}"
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
	extensionID extension.ID,
) (
	req extuiview.ActionRequest,
	err error,
) {
	if b.ID == "" {
		return req, problem.New(problem.InvalidArgument, missingAction)
	}
	caller, err := b.caller(extensionID)
	if err != nil {
		return req, err
	}
	held, err := consent.ParseDeleteConsent(b.Consent)
	if err != nil {
		return req, err
	}
	resumeConsent, err := consent.ParseDeleteConsent(b.ResumeConsent)
	if err != nil {
		return req, err
	}
	return extuiview.ActionRequest{
		Extension:     extensionID,
		Action:        b.ID,
		Values:        string(b.Values),
		Caller:        caller,
		SpaceID:       b.SpaceID,
		FolderID:      b.FolderID,
		ThreadID:      b.ThreadID,
		Consent:       held,
		ResumeConsent: resumeConsent,
	}, nil
}

func (b actionBody) caller(
	extensionID extension.ID,
) (
	caller extuiview.Caller,
	err error,
) {
	switch b.Origin {
	case originPage:
		return extuiview.Caller{Kind: extuiview.CallerPage, Page: extensionID}, nil
	case originUser:
		return extuiview.Caller{Kind: extuiview.CallerDirect}, nil
	}
	return caller, problem.New(problem.InvalidArgument, fmt.Sprintf(badOrigin, b.Origin))
}

func (b actionBody) view(
	result extuiview.ActionResult,
) (
	view actionView,
) {
	view.Value = result.Value
	if b.Origin == originUser {
		view.Then = result.Then
	}
	return view
}
