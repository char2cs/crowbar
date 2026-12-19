package mcp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/domain/trace"

	"github.com/char2cs/crowbar/api/internal/app/flow/toolset"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

const (
	emptyArguments = "{}"
	offSuffix      = " is off"
	approvalSuffix = " needs approval in Settings › Extensions"
	resultLimit    = 1 << 20
	truncationNote = "\n[result truncated: it exceeded 1 MiB]"
	prefixOpen     = "[from extension "
	prefixClose    = "]\n"
	tagFirst       = 0xE0000
	tagLast        = 0xE007F
)

func (d *Dispatch) callExtension(
	ctx context.Context,
	call dispatchCall,
	name string,
	args json.RawMessage,
) (
	text string,
	images []mcp.Image,
	err error,
) {
	id, err := extensionID(call.server)
	if err != nil {
		return "", nil, err
	}
	standing, err := d.directory.Standing(ctx, id)
	if err != nil {
		return "", nil, fmt.Errorf("mcp: standing of %s: %w", id, err)
	}
	if refusal := refusalOf(standing); refusal != nil {
		return "", nil, refusal
	}
	found, err := d.locate(ctx, call.caller)
	if err != nil {
		return "", nil, err
	}
	built, err := d.callContext(id, call, found)
	if err != nil {
		return "", nil, err
	}
	result, err := d.extensions.Tool(ctx, id, name, argumentsOf(args), call.caller.ProviderID, built)
	if err != nil {
		return "", nil, err
	}
	shaped := shape(id.String(), result)
	if result.IsError {
		return "", nil, errors.New(shaped.text)
	}
	return shaped.text, shaped.images, nil
}

func (d *Dispatch) instructions(
	ctx context.Context,
	server string,
) (
	string,
	error,
) {
	if server == toolset.CoreServer {
		return "", nil
	}
	id, err := extensionID(server)
	if err != nil {
		return "", err
	}
	standing, err := d.directory.Standing(ctx, id)
	if err != nil {
		return "", fmt.Errorf("mcp: standing of %s: %w", id, err)
	}
	return standing.Description, nil
}

func (d *Dispatch) callContext(
	id domainextension.ID,
	call dispatchCall,
	found dispatchLocation,
) (
	built extension.CallContext,
	err error,
) {
	key, err := idempotency.NewKey(fmt.Sprintf("%s/%s/%s", call.owner, call.session, call.rpcID))
	if err != nil {
		return built, fmt.Errorf("mcp: idempotency key: %w", err)
	}
	trace, err := trace.NewID(d.identifiers.New())
	if err != nil {
		return built, fmt.Errorf("mcp: trace id: %w", err)
	}
	built.SpaceID = found.caller.SpaceID
	built.SpaceRoot = found.spaceRoot
	built.FolderID = found.caller.Folder.ID
	built.ThreadID = thread.ID(found.caller.ThreadID)
	built.Cwd = found.caller.Folder.Path
	built.TraceID = trace
	built.IdempotencyKey = key
	if found.caller.Folder.Owner().String() == id.String() {
		built.FolderKey = extension.FolderKey(found.caller.Folder.OwnerKey)
	}
	built.OwnedFolder = nearestOwned(found, id)
	return built, nil
}

func nearestOwned(
	found dispatchLocation,
	id domainextension.ID,
) extension.FolderKey {
	current := found.caller.Folder
	for range len(found.tree.Folders()) {
		if current.Owner().String() == id.String() {
			return extension.FolderKey(current.OwnerKey)
		}
		parent, exists := found.tree.Folder(current.Parent)
		if !exists {
			return ""
		}
		current = parent
	}
	return ""
}

func refusalOf(
	standing ExtcallStanding,
) error {
	if !standing.Enabled {
		return errors.New(standing.Name + offSuffix)
	}
	if !standing.Granted {
		return errors.New(standing.Name + approvalSuffix)
	}
	return nil
}

func extensionID(
	server string,
) (
	id domainextension.ID,
	err error,
) {
	raw, ok := strings.CutPrefix(server, toolset.CoreServer+"_")
	if !ok {
		return "", fmt.Errorf("mcp: server %q: %w", server, toolset.ErrUnknownServer)
	}
	return domainextension.NewID(raw)
}

func argumentsOf(
	args json.RawMessage,
) string {
	if len(args) == 0 {
		return emptyArguments
	}
	return string(args)
}

func shape(
	extensionID string,
	result runtime.ToolResult,
) extcallShaped {
	text, images, truncated := capped(stripped(result.Text), result)
	if truncated {
		text += truncationNote
	}
	return extcallShaped{text: prefixOpen + extensionID + prefixClose + text, images: images}
}

func capped(
	text string,
	result runtime.ToolResult,
) (
	kept string,
	images []mcp.Image,
	truncated bool,
) {
	kept = cut(text, resultLimit)
	truncated = len(kept) < len(text)
	budget := resultLimit - len(kept)
	for _, image := range result.Images {
		if len(image.F1) > budget {
			truncated = true
			continue
		}
		budget -= len(image.F1)
		images = append(images, mcp.Image{MIMEType: image.F0, Data: base64.StdEncoding.EncodeToString(image.F1)})
	}
	return kept, images, truncated
}

func cut(
	text string,
	limit int,
) string {
	if len(text) <= limit {
		return text
	}
	end := limit
	for end > 0 && !utf8.RuneStart(text[end]) {
		end--
	}
	return text[:end]
}

func stripped(
	text string,
) string {
	return strings.Map(func(r rune) rune {
		if droppable(r) {
			return -1
		}
		return r
	}, strings.ToValidUTF8(text, ""))
}

func droppable(
	r rune,
) bool {
	if r >= tagFirst && r <= tagLast {
		return true
	}
	return unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t'
}
