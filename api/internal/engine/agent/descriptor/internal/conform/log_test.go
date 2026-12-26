package conform_test

import (
	"bytes"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/core/svgicon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform"
)

func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var out bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&out, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return &out
}

func TestLogAll_ABlockedDescriptorIsAnErrorWithItsRuleAndLine(t *testing.T) {
	out := captureLog(t)
	catalog := memoryCatalog{
		embedded:  map[string][]byte{"claude": cleanDescriptor("claude")},
		overrides: map[string][]byte{"acme": []byte(blockedDescriptor)},
	}

	conform.LogAll(t.Context(), catalog, svgicon.NewValidator())

	logged := out.String()
	assert.Contains(t, logged, "level=ERROR")
	assert.Contains(t, logged, `msg="agent: descriptor blocked"`)
	assert.Contains(t, logged, "provider=acme")
	assert.Contains(t, logged, "rule=load.spawn_command")
	assert.Contains(t, logged, "line=2")
	assert.NotContains(t, logged, "provider=claude", "the shipped claude descriptor is clean")
}

func TestLogAll_ARefusedOverrideSaysTheShippedDescriptorRuns(t *testing.T) {
	out := captureLog(t)
	catalog := memoryCatalog{
		embedded:  map[string][]byte{"codex": cleanDescriptor("codex")},
		overrides: map[string][]byte{"codex": []byte("id: codex\nspawn:\n  cmd: codex\n")},
	}

	conform.LogAll(t.Context(), catalog, svgicon.NewValidator())

	logged := out.String()
	assert.Contains(t, logged, "running the shipped descriptor")
	assert.Contains(t, logged, "rule=load.spawn_command")
	assert.Contains(t, logged, `msg="agent: descriptor override refused"`)
	assert.NotContains(t, logged, "descriptor blocked")
}

func TestLogAll_AWarningIsLoggedAsAWarning(t *testing.T) {
	out := captureLog(t)
	catalog := memoryCatalog{embedded: map[string][]byte{"claude": complete("")}}

	conform.LogAll(t.Context(), catalog, svgicon.NewValidator())

	logged := out.String()
	assert.Contains(t, logged, "level=WARN")
	assert.Contains(t, logged, `msg="agent: descriptor warning"`)
	assert.Contains(t, logged, "rule=events.permission_missing")
}

func TestLogAll_ACatalogFailureIsLoggedOnce(t *testing.T) {
	out := captureLog(t)

	conform.LogAll(t.Context(), memoryCatalog{listErr: errCatalogDown}, svgicon.NewValidator())

	assert.Contains(t, out.String(), `msg="agent: validate descriptors"`)
	assert.Contains(t, out.String(), "catalog down")
}
