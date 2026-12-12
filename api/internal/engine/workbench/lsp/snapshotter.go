package lsp

import domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"

type Snapshotter interface {
	DiagnosticsSnapshot(
		cwd string,
	) []domlsp.Diagnostic
}
