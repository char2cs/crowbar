package request

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/endpoint"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
)

const (
	argChat        = "chat"
	argSpace       = "space"
	chatQuery      = "chat"
	runnerHeader   = "X-Crowbar-Runner-Token"
	authHeader     = "Authorization"
	bearerPrefix   = "Bearer "
	tokenPath      = "/testhooks/token"
	spacesPrefix   = "/v1/spaces/"
	threadsSegment = "/threads/"
	runnersSegment = "/runners/"
)

var (
	ErrNoRunnerChat  = errors.New("variant: a runner step needs the chat argument")
	ErrNoRunnerSpace = errors.New("variant: a runner step off a space path needs the space argument")
	ErrNoDeviceLink  = errors.New("variant: the scenario declares no device listener for a runner request off the runner routes")
	ErrNoRunnerToken = errors.New("variant: the engine issued no runner token")
)

func PrepareAs(
	ctx context.Context,
	session stage.Session,
	to Destination,
	call invoke.Call,
) (
	next attempt,
	err error,
) {
	if to.As != script.AsRunner {
		return prepareCall(session, to, call)
	}
	stripped, target, err := splitTarget(session.Scope, call)
	if err != nil {
		return attempt{}, err
	}
	if next, err = prepareCall(session, to, stripped); err != nil {
		return attempt{}, err
	}
	token, err := runnerTokenFor(ctx, next.Link, next.Request, target)
	if err != nil {
		return attempt{}, err
	}
	next.Request = withToken(next.Request, token)
	if isRunnerRoute(next.Request) {
		return next, nil
	}
	if session.Device == nil {
		return attempt{}, fmt.Errorf("prepare runner request %s: %w", next.Request.Path, ErrNoDeviceLink)
	}
	next.Link = session.Device
	return next, nil
}

func isRunnerRoute(
	request binding.Request,
) bool {
	return strings.Contains(request.Path, runnersSegment)
}

func withToken(
	request binding.Request,
	token string,
) (
	authorized binding.Request,
) {
	authorized = request
	authorized.Header = request.Header.Clone()
	if authorized.Header == nil {
		authorized.Header = http.Header{}
	}
	if isRunnerRoute(request) {
		authorized.Header.Set(runnerHeader, token)
		return authorized
	}
	authorized.Header.Set(authHeader, bearerPrefix+token)
	return authorized
}

func runnerTokenFor(
	ctx context.Context,
	link endpoint.Link,
	request binding.Request,
	target runnerTarget,
) (
	token string,
	err error,
) {
	space := target.space
	if onSpace, isSpacePath := strings.CutPrefix(request.Path, spacesPrefix); isSpacePath {
		space, _, _ = strings.Cut(onSpace, "/")
	}
	if space == "" {
		return "", fmt.Errorf("authorize runner %s: %w", request.Path, ErrNoRunnerSpace)
	}
	return issueToken(ctx, link, spacesPrefix+space+threadsSegment+target.chat)
}

func issueToken(
	ctx context.Context,
	link endpoint.Link,
	chatPath string,
) (
	token string,
	err error,
) {
	response, err := link.Do(ctx, binding.Request{
		Method: http.MethodGet,
		Path:   tokenPath,
		Query:  url.Values{chatQuery: {chatPath}},
	})
	if err != nil {
		return "", fmt.Errorf("issue runner token for %s: %w", chatPath, err)
	}
	var issued struct {
		Token string `json:"token"`
	}
	decoded := json.Unmarshal(response.Body, &issued) == nil
	issuedToken := response.Status == http.StatusOK && decoded && issued.Token != ""
	if !issuedToken {
		return "", fmt.Errorf("issue runner token for %s: status %d: %w", chatPath, response.Status, ErrNoRunnerToken)
	}
	return issued.Token, nil
}
