package variant

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

const (
	argChat        = "chat"
	chatQuery      = "chat"
	runnerHeader   = "X-Crowbar-Runner-Token"
	tokenPath      = "/testhooks/token"
	chatsSegment   = "/chats/"
	runnersSegment = "/chats/runners/"
)

var (
	ErrNoRunnerChat  = errors.New("variant: a runner step needs the chat argument")
	ErrNotRunnerCall = errors.New("variant: the action is not a runner route")
	ErrNoRunnerToken = errors.New("variant: the engine issued no runner token")
)

func prepareAs(
	ctx context.Context,
	session Session,
	to destination,
	call scenario.Call,
) (
	next attempt,
	err error,
) {
	if to.as != scenario.AsRunner {
		return prepareCall(session, to, call)
	}
	stripped, chat, err := splitChat(session.Scope, call)
	if err != nil {
		return attempt{}, err
	}
	if next, err = prepareCall(session, to, stripped); err != nil {
		return attempt{}, err
	}
	if next.request, err = authorizeRunner(ctx, next.link, next.request, chat); err != nil {
		return attempt{}, err
	}
	return next, nil
}

func splitChat(
	scope *Scope,
	call scenario.Call,
) (
	stripped scenario.Call,
	chat string,
	err error,
) {
	raw, found := call.Args[argChat]
	if !found {
		return call, "", ErrNoRunnerChat
	}
	if chat, err = scope.ExpandText(fmt.Sprint(raw)); err != nil {
		return call, "", err
	}
	stripped = call
	stripped.Args = maps.Clone(call.Args)
	delete(stripped.Args, argChat)
	return stripped, chat, nil
}

func authorizeRunner(
	ctx context.Context,
	link Link,
	request binding.Request,
	chat string,
) (
	authorized binding.Request,
	err error,
) {
	base, _, isRunner := strings.Cut(request.Path, runnersSegment)
	if !isRunner {
		return binding.Request{}, fmt.Errorf("authorize runner %s: %w", request.Path, ErrNotRunnerCall)
	}
	token, err := issueToken(ctx, link, base+chatsSegment+chat)
	if err != nil {
		return binding.Request{}, err
	}
	authorized = request
	authorized.Header = request.Header.Clone()
	if authorized.Header == nil {
		authorized.Header = http.Header{}
	}
	authorized.Header.Set(runnerHeader, token)
	return authorized, nil
}

func issueToken(
	ctx context.Context,
	link Link,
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
