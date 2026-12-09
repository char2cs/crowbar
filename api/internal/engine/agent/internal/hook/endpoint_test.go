package hook_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/hookurl"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/hook"
)

type recordingSink struct {
	bases []string
}

func (r *recordingSink) SetHookBase(
	base string,
) {
	r.bases = append(r.bases, base)
}

func TestEndpointInject(t *testing.T) {
	cases := []struct {
		name      string
		published string
	}{
		{name: "published", published: "http://127.0.0.1:4100"},
		{name: "not published"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			require.NoError(t, publish(home, tc.published))
			sink := &recordingSink{}

			hook.NewEndpoint(home).Inject(context.Background(), sink)

			require.Equal(t, []string{tc.published}, sink.bases)
		})
	}
}

func publish(
	home string,
	url string,
) error {
	if url == "" {
		return nil
	}
	return hookurl.Publish(home, url)
}
