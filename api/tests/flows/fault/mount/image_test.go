package mount_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fault/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/fault/mount"
)

type scriptedImages struct {
	refused string
	output  string
	seen    [][]string
}

func (s *scriptedImages) run(
	_ context.Context,
	args ...string,
) (
	[]byte,
	error,
) {
	s.seen = append(s.seen, args)
	if args[0] == s.refused {
		return []byte(s.output), testkit.ErrBoom
	}
	return nil, nil
}

func TestImageIsCreatedAttachedAndRemoved(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "home")
	file := dir + ".dmg"
	images := &scriptedImages{}
	image := mount.NewImage(dir, limitedBytes, images.run)
	require.NoError(t, image.Mount(context.Background()))
	require.NoError(t, os.WriteFile(file, nil, testkit.ScratchMode))

	require.NoError(t, image.Unmount(context.Background()))

	require.NoFileExists(t, file)
	require.Equal(t, [][]string{
		{"create", "-quiet", "-size", "1024k", "-fs", "HFS+", "-volname", "limited", file},
		{"attach", "-quiet", "-nobrowse", "-mountpoint", dir, file},
		{"detach", "-quiet", dir},
	}, images.seen)
}

func useImage(
	image mount.Image,
) error {
	if err := image.Mount(context.Background()); err != nil {
		return err
	}
	return image.Unmount(context.Background())
}

func TestImageReportsWhatFailed(t *testing.T) {
	cases := []struct {
		refused string
		output  string
		want    error
	}{
		{refused: "create", output: "create failed - Operation not permitted", want: mount.ErrMountDenied},
		{refused: "attach", output: "attach failed - Operation not permitted", want: mount.ErrMountDenied},
		{refused: "detach", output: "Resource busy", want: testkit.ErrBoom},
	}
	for _, tc := range cases {
		t.Run(tc.refused, func(t *testing.T) {
			images := &scriptedImages{refused: tc.refused, output: tc.output}

			err := useImage(mount.NewImage(filepath.Join(t.TempDir(), "home"), limitedBytes, images.run))

			require.ErrorIs(t, err, tc.want)
			require.ErrorContains(t, err, tc.refused+" image")
		})
	}
}
