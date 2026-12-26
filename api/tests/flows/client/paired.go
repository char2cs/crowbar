package client

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
)

const (
	contentTypeHeader = "Content-Type"
	contentTypeJSON   = "application/json"
	authHeader        = "Authorization"
	bearerPrefix      = "Bearer "
)

var ErrPairRefused = errors.New("client: engine refused the pairing code")

type Paired struct {
	endpoint Endpoint
	http     *http.Client
	token    string
	clientID string
}

func Pair(
	ctx context.Context,
	endpoint Endpoint,
	redeem binding.Request,
) (
	paired *Paired,
	err error,
) {
	paired = &Paired{endpoint: endpoint, http: endpoint.HTTPClient()}
	response, err := paired.Do(ctx, redeem)
	if err != nil {
		return nil, fmt.Errorf("pair: %w", err)
	}
	if response.Status != http.StatusOK {
		return nil, fmt.Errorf("pair: status %d: %w", response.Status, ErrPairRefused)
	}
	var granted struct {
		Token    string `json:"token"`
		ClientID string `json:"clientId"`
	}
	if err = response.Data(&granted); err != nil {
		return nil, fmt.Errorf("pair: %w", err)
	}
	paired.token = granted.Token
	paired.clientID = granted.ClientID
	return paired, nil
}

func Local(
	endpoint Endpoint,
) *Paired {
	return &Paired{endpoint: endpoint, http: endpoint.HTTPClient()}
}

func (p *Paired) Token() string {
	return p.token
}

func (p *Paired) ClientID() string {
	return p.clientID
}

func (p *Paired) Endpoint() Endpoint {
	return p.endpoint
}

func (p *Paired) Close() {
	p.http.CloseIdleConnections()
}

func (p *Paired) Authorize(
	header http.Header,
) {
	if p.token != "" {
		header.Set(authHeader, bearerPrefix+p.token)
	}
}

func (p *Paired) Do(
	ctx context.Context,
	request binding.Request,
) (
	response Response,
	err error,
) {
	target := p.endpoint.URL(request.Path)
	if len(request.Query) > 0 {
		target += "?" + request.Query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, request.Method, target, bytes.NewReader(request.Body))
	if err != nil {
		return response, fmt.Errorf("do %s %s: %w", request.Method, request.Path, err)
	}
	if len(request.Body) > 0 {
		req.Header.Set(contentTypeHeader, contentTypeJSON)
	}
	maps.Copy(req.Header, request.Header)
	p.Authorize(req.Header)
	res, err := p.http.Do(req)
	if err != nil {
		return response, fmt.Errorf("do %s %s: %w", request.Method, request.Path, err)
	}
	defer func() { err = errors.Join(err, res.Body.Close()) }()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return response, fmt.Errorf("do %s %s: read body: %w", request.Method, request.Path, err)
	}
	return Response{Status: res.StatusCode, Body: body}, nil
}
