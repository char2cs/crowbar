package extcall

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/caller"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/frame"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/port"
	"github.com/char2cs/crowbar/api/internal/app/flow/toolset"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/domain/trace"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
	extshape "github.com/char2cs/crowbar/api/internal/engine/extension/shape"
	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

const (
	offSuffix      = " is off"
	approvalSuffix = " needs approval in Settings › Extensions"
	resultLimit    = 1 << 20
	truncationNote = "\n[result truncated: it exceeded 1 MiB]"
	prefixOpen     = "[from extension "
	prefixClose    = "]\n"
	tagFirst       = 0xE0000
	tagLast        = 0xE007F
)

type Tools interface {
	Call(
		ctx context.Context,
		call frame.Call,
		name string,
		args json.RawMessage,
	) (
		text string,
		images []mcp.Image,
		err error,
	)
	Instructions(
		ctx context.Context,
		server string,
	) (
		string,
		error,
	)
}

type tools struct {
	directory   Directory
	extensions  Extensions
	identifiers port.Identifiers
	locator     frame.Locator
}

func New(
	directory Directory,
	extensions Extensions,
	identifiers port.Identifiers,
	locator frame.Locator,
) Tools {
	return &tools{directory: directory, extensions: extensions, identifiers: identifiers, locator: locator}
}

func (t *tools) Call(
	ctx context.Context,
	call frame.Call,
	name string,
	args json.RawMessage,
) (
	text string,
	images []mcp.Image,
	err error,
) {
	id, err := extensionID(call.Server)
	if err != nil {
		return "", nil, err
	}
	standing, err := t.directory.Standing(ctx, id)
	if err != nil {
		return "", nil, fmt.Errorf("mcp: standing of %s: %w", id, err)
	}
	if refusal := refusalOf(standing); refusal != nil {
		return "", nil, refusal
	}
	found, err := t.locator.Locate(ctx, call.Caller)
	if err != nil {
		return "", nil, err
	}
	built, err := t.callContext(id, call, found)
	if err != nil {
		return "", nil, err
	}
	result, err := t.extensions.Tool(ctx, id, name, argumentsOf(args), call.Caller.ProviderID, built)
	if err != nil {
		return "", nil, err
	}
	out := shape(id.String(), result)
	if result.IsError {
		return "", nil, errors.New(out.text)
	}
	return out.text, out.images, nil
}

func (t *tools) Instructions(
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
	standing, err := t.directory.Standing(ctx, id)
	if err != nil {
		return "", fmt.Errorf("mcp: standing of %s: %w", id, err)
	}
	return standing.Description, nil
}

func (t *tools) callContext(
	id extension.ID,
	call frame.Call,
	found frame.Location,
) (
	built extshape.CallContext,
	err error,
) {
	key, err := idempotency.NewKey(fmt.Sprintf("%s/%s/%s", call.Owner, call.Session, call.RPCID))
	if err != nil {
		return built, fmt.Errorf("mcp: idempotency key: %w", err)
	}
	trace, err := trace.NewID(t.identifiers.New())
	if err != nil {
		return built, fmt.Errorf("mcp: trace id: %w", err)
	}
	built.SpaceID = found.Caller.SpaceID
	built.SpaceRoot = found.SpaceRoot
	built.FolderID = found.Caller.Folder.ID
	built.ThreadID = thread.ID(found.Caller.ThreadID)
	built.Cwd = found.Caller.Folder.Path
	built.TraceID = trace
	built.IdempotencyKey = key
	if found.Caller.Folder.Owner().String() == id.String() {
		built.FolderKey = extshape.FolderKey(found.Caller.Folder.OwnerKey)
	}
	built.OwnedFolder = nearestOwned(found, id)
	return built, nil
}

func nearestOwned(
	found frame.Location,
	id extension.ID,
) extshape.FolderKey {
	current := found.Caller.Folder
	for range len(found.Tree.Folders()) {
		if current.Owner().String() == id.String() {
			return extshape.FolderKey(current.OwnerKey)
		}
		parent, exists := found.Tree.Folder(current.Parent)
		if !exists {
			return ""
		}
		current = parent
	}
	return ""
}

func refusalOf(
	standing Standing,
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
	id extension.ID,
	err error,
) {
	raw, ok := strings.CutPrefix(server, toolset.CoreServer+"_")
	if !ok {
		return "", fmt.Errorf("mcp: server %q: %w", server, toolset.ErrUnknownServer)
	}
	return extension.NewID(raw)
}

func argumentsOf(
	args json.RawMessage,
) string {
	if len(args) == 0 {
		return caller.EmptyArguments
	}
	return string(args)
}

func shape(
	extensionID string,
	result wittypes.ToolResult,
) shaped {
	text, images, truncated := capped(stripped(result.Text), result)
	if truncated {
		text += truncationNote
	}
	return shaped{text: prefixOpen + extensionID + prefixClose + text, images: images}
}

func capped(
	text string,
	result wittypes.ToolResult,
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
