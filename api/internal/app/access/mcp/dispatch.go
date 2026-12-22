package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/caller"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/extcall"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/frame"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/port"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/stream"
	"github.com/char2cs/crowbar/api/internal/app/model/mcpview"
	enginemcp "github.com/char2cs/crowbar/api/internal/engine/mcp"
)

const methodInitialize = "initialize"

type dispatch struct {
	engine      port.Engine
	runners     port.Runners
	servers     port.Servers
	core        port.Core
	extensions  extcall.Extcall
	locator     frame.Locator
	identifiers port.Identifiers
	bus         stream.Bus
	streams     stream.Registry
}

func (d *dispatch) Runner(
	ctx context.Context,
	req mcpview.Request,
) (
	mcpview.Response,
	error,
) {
	verified, err := d.runners.Verify(ctx, req.Token, req.Server)
	if err != nil {
		return mcpview.Response{}, fmt.Errorf("mcp: verify runner: %w", err)
	}
	return d.dispatch(ctx, req, verified)
}

func (d *dispatch) Relay(
	ctx context.Context,
	req mcpview.Request,
) (
	mcpview.Response,
	error,
) {
	verified, err := d.runners.VerifyRelay(ctx, req.Token, req.Server)
	if err != nil {
		return mcpview.Response{}, fmt.Errorf("mcp: verify relay: %w", err)
	}
	return d.dispatch(ctx, req, verified)
}

func (d *dispatch) dispatch(
	ctx context.Context,
	req mcpview.Request,
	verified caller.Verified,
) (
	resp mcpview.Response,
	err error,
) {
	var head frame.Frame
	if json.Unmarshal(req.Body, &head) != nil {
		head = frame.Frame{}
	}
	tools, err := d.listing(ctx, verified.ProviderID, req.Server)
	if err != nil {
		return mcpview.Response{}, err
	}
	session := req.SessionID
	instructions := ""
	if head.Method == methodInitialize || session == "" {
		session = d.identifiers.New()
	}
	if head.Method == methodInitialize {
		resp.SessionID = session
		if instructions, err = d.extensions.Instructions(ctx, req.Server); err != nil {
			return mcpview.Response{}, err
		}
	}
	set := &serverTools{
		access: d,
		call:   frame.Call{Caller: verified, Owner: req.Owner, Server: req.Server, Session: session, RPCID: string(head.ID)},
		tools:  tools,
	}
	resp.Body, resp.Send = d.engine.Serve(ctx, enginemcp.Request{
		Server:       req.Server,
		Instructions: instructions,
		Body:         req.Body,
	}, set)
	return resp, nil
}

func (d *dispatch) listing(
	ctx context.Context,
	providerID string,
	server string,
) (
	tools []enginemcp.Tool,
	err error,
) {
	tools, err = d.servers.Tools(ctx, providerID, server)
	if err != nil {
		return nil, fmt.Errorf("mcp: list %s: %w", server, err)
	}
	return tools, nil
}

func New(
	engine port.Engine,
	runners port.Runners,
	folders caller.Folders,
	spaces port.Spaces,
	servers port.Servers,
	core port.Core,
	directory extcall.Directory,
	extensions extcall.Extensions,
	identifiers port.Identifiers,
	bus stream.Bus,
) Access {
	locator := frame.NewLocator(folders, spaces)
	return &dispatch{
		engine:      engine,
		runners:     runners,
		servers:     servers,
		core:        core,
		extensions:  extcall.New(directory, extensions, identifiers, locator),
		locator:     locator,
		identifiers: identifiers,
		bus:         bus,
		streams:     stream.NewRegistry(),
	}
}
