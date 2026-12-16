//go:build integration

package tests

import "testing"

type providerPref struct {
	ID       string `json:"id"`
	Disabled bool   `json:"disabled"`
}

func putProviderPrefs(
	t *testing.T,
	h *harness,
	prefs ...providerPref,
) {
	t.Helper()
	var out []map[string]any
	h.put("/v0/settings/chat/providers", map[string]any{"providers": prefs}, &out)
}
