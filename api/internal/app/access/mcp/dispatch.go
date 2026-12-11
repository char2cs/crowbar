package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/toolset"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/core/metadata"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
	enginemcp "github.com/char2cs/crowbar/api/internal/engine/mcp"
)

const methodInitialize = "initialize"

type Dispatch struct {
	runners     DispatchRunners
	folders     folder.Reader
	spaces      DispatchSpaces
	servers     DispatchServers
	core        DispatchCore
	directory   ExtcallDirectory
	extensions  ExtcallExtensions
	identifiers DispatchIdentifiers
	bus         StreamBus
	streams     *streamRegistry
}

func (d *Dispatch) Runner(
	ctx context.Context,
	req DispatchRequest,
) (
	DispatchResponse,
	error,
) {
	verified, err := d.runners.Verify(ctx, req.Token, req.Server)
	if err != nil {
		return DispatchResponse{}, fmt.Errorf("mcp: verify runner: %w", err)
	}
	return d.dispatch(ctx, req, verified)
}

func (d *Dispatch) Relay(
	ctx context.Context,
	req DispatchRequest,
) (
	DispatchResponse,
	error,
) {
	verified, err := d.runners.VerifyRelay(ctx, req.Token, req.Server)
	if err != nil {
		return DispatchResponse{}, fmt.Errorf("mcp: verify relay: %w", err)
	}
	return d.dispatch(ctx, req, verified)
}

func (d *Dispatch) dispatch(
	ctx context.Context,
	req DispatchRequest,
	verified agent.Caller,
) (
	resp DispatchResponse,
	err error,
) {
	var head dispatchFrame
	if json.Unmarshal(req.Body, &head) != nil {
		head = dispatchFrame{}
	}
	tools, refusal, err := d.listing(ctx, verified.ProviderID, req.Server)
	if err != nil {
		return DispatchResponse{}, err
	}
	session := req.SessionID
	instructions := ""
	if head.Method == methodInitialize {
		session = d.identifiers.New()
		resp.SessionID = session
		if instructions, err = d.instructions(ctx, req.Server); err != nil {
			return DispatchResponse{}, err
		}
	}
	set := &dispatchServerTools{
		access:  d,
		call:    dispatchCall{caller: verified, owner: req.Owner, server: req.Server, session: session, rpcID: string(head.ID)},
		tools:   tools,
		refusal: refusal,
	}
	resp.Body, resp.Send = enginemcp.Serve(ctx, enginemcp.Request{
		Server:       req.Server,
		Version:      metadata.GetVersion(),
		Instructions: instructions,
		Body:         req.Body,
	}, set)
	return resp, nil
}

func (d *Dispatch) listing(
	ctx context.Context,
	providerID string,
	server string,
) (
	tools []enginemcp.Tool,
	refusal error,
	err error,
) {
	tools, err = d.servers.Tools(ctx, providerID, server)
	if errors.Is(err, toolset.ErrToolsDisabled) {
		return nil, err, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("mcp: list %s: %w", server, err)
	}
	return tools, nil, nil
}

func (d *Dispatch) locate(
	ctx context.Context,
	verified agent.Caller,
) (
	found dispatchLocation,
	err error,
) {
	snapshot, err := d.folders.Tree(ctx, verified.SpaceID)
	if err != nil {
		return found, fmt.Errorf("mcp: folders of space %s: %w", verified.SpaceID, err)
	}
	placement, placed := snapshot.Tree.Placement(domain.ThreadID(verified.ThreadID))
	if !placed {
		return found, fmt.Errorf("mcp: thread %s: %w", verified.ThreadID, problem.ErrNotFound)
	}
	held, exists := snapshot.Tree.Folder(placement.Folder)
	if !exists {
		return found, fmt.Errorf("mcp: folder %s: %w", placement.Folder, problem.ErrNotFound)
	}
	root, err := d.spaces.Get(ctx, verified.SpaceID)
	if err != nil {
		return found, fmt.Errorf("mcp: space %s: %w", verified.SpaceID, err)
	}
	return dispatchLocation{
		caller: DispatchCaller{
			ThreadID:   verified.ThreadID,
			SpaceID:    verified.SpaceID,
			ProviderID: verified.ProviderID,
			Folder:     held,
		},
		tree:      snapshot.Tree,
		spaceRoot: root.Root,
	}, nil
}

func (d *Dispatch) callCore(
	ctx context.Context,
	call dispatchCall,
	name string,
	args json.RawMessage,
) (
	text string,
	images []enginemcp.Image,
	err error,
) {
	found, err := d.locate(ctx, call.caller)
	if err != nil {
		return "", nil, err
	}
	return d.core.Call(ctx, found.caller, name, args)
}

func (t *dispatchServerTools) Tools() []enginemcp.Tool {
	return t.tools
}

func (t *dispatchServerTools) Call(
	ctx context.Context,
	name string,
	args json.RawMessage,
) (
	string,
	error,
) {
	text, _, err := t.CallWithImages(ctx, name, args)
	return text, err
}

func (t *dispatchServerTools) CallWithImages(
	ctx context.Context,
	name string,
	args json.RawMessage,
) (
	text string,
	images []enginemcp.Image,
	err error,
) {
	if t.refusal != nil {
		return "", nil, t.refusal
	}
	if t.call.server == toolset.CoreServer {
		return t.access.callCore(ctx, t.call, name, args)
	}
	return t.access.callExtension(ctx, t.call, name, args)
}
