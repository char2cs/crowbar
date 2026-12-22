package shell

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math/bits"
	"os/exec"
	"slices"
	"strings"
)

const (
	appWindowClass  = "crowbar"
	clientsProperty = "_NET_CLIENT_LIST_STACKING"
	classProperty   = "WM_CLASS"
	windowSeparator = ","
)

var ErrNoAppWindow = errors.New("shell: the window manager lists no window of the app")

type Screenshots struct {
	xwd     string
	xprop   string
	display string
}

func NewScreenshots(
	xwd string,
	xprop string,
	display string,
) Screenshots {
	return Screenshots{xwd: xwd, xprop: xprop, display: display}
}

func (s Screenshots) Screenshot(
	ctx context.Context,
) (
	encoded []byte,
	err error,
) {
	target, err := s.target(ctx)
	if err != nil {
		return nil, fmt.Errorf("screenshot: %w", err)
	}
	raw, err := s.run(ctx, s.xwd, append(target, "-silent")...)
	if err != nil {
		return nil, fmt.Errorf("screenshot: capture %v: %w", target, err)
	}
	decoded, err := decodeXWD(raw)
	if err != nil {
		return nil, fmt.Errorf("screenshot: %w", err)
	}
	var buffer bytes.Buffer
	if err = png.Encode(&buffer, decoded); err != nil {
		return nil, fmt.Errorf("screenshot: encode: %w", err)
	}
	return buffer.Bytes(), nil
}

func (s Screenshots) target(
	ctx context.Context,
) (
	args []string,
	err error,
) {
	root := []string{"-root"}
	if s.xprop == "" {
		return root, nil
	}
	check, err := s.run(ctx, s.xprop, "-root", managerCheckProperty)
	if err != nil {
		return nil, fmt.Errorf("find window manager: %w", err)
	}
	if !bytes.Contains(check, []byte(managerReadyMarker)) {
		return root, nil
	}
	window, err := s.appWindow(ctx)
	if err != nil {
		return nil, err
	}
	return []string{"-id", window}, nil
}

func (s Screenshots) appWindow(
	ctx context.Context,
) (
	window string,
	err error,
) {
	listed, err := s.run(ctx, s.xprop, "-root", clientsProperty)
	if err != nil {
		return "", fmt.Errorf("list windows: %w", err)
	}
	_, ids, _ := strings.Cut(string(listed), managerReadyMarker)
	stacked := strings.Split(ids, windowSeparator)
	for _, candidate := range slices.Backward(stacked) {
		id := strings.TrimSpace(candidate)
		if id == "" {
			continue
		}
		class, classErr := s.run(ctx, s.xprop, "-id", id, classProperty)
		if classErr != nil {
			return "", fmt.Errorf("read class of window %s: %w", id, classErr)
		}
		if strings.Contains(strings.ToLower(string(class)), appWindowClass) {
			return id, nil
		}
	}
	return "", ErrNoAppWindow
}

func (s Screenshots) run(
	ctx context.Context,
	tool string,
	args ...string,
) (
	stdout []byte,
	err error,
) {
	if s.display != "" {
		args = append(args, "-display", s.display)
	}
	return output(ctx, &exec.Cmd{Path: tool, Args: append([]string{tool}, args...)})
}

const (
	xwdHeaderWords     = 25
	xwdWordBytes       = 4
	xwdColormapBytes   = 12
	xwdSizeIndex       = 0
	xwdByteOrderIndex  = 7
	xwdBitsIndex       = 11
	xwdLineIndex       = 12
	xwdRedIndex        = 14
	xwdGreenIndex      = 15
	xwdBlueIndex       = 16
	xwdColormapIndex   = 19
	xwdWidthIndex      = 4
	xwdHeightIndex     = 5
	xwdMostSignificant = 1
	xwdWidePixelBits   = 32
	xwdPackedPixelBits = 24
	bitsPerByte        = 8
	channelMax         = 0xff
)

var ErrUnsupportedImage = errors.New("shell: unsupported xwd image")

func decodeXWD(
	data []byte,
) (
	decoded image.Image,
	err error,
) {
	if len(data) < xwdHeaderWords*xwdWordBytes {
		return nil, fmt.Errorf("decode xwd: truncated header: %w", ErrUnsupportedImage)
	}
	var header [xwdHeaderWords]uint32
	for index := range header {
		header[index] = binary.BigEndian.Uint32(data[index*xwdWordBytes:])
	}
	if header[xwdBitsIndex] != xwdWidePixelBits && header[xwdBitsIndex] != xwdPackedPixelBits {
		return nil, fmt.Errorf("decode xwd: %d bits per pixel: %w", header[xwdBitsIndex], ErrUnsupportedImage)
	}
	offset := int(header[xwdSizeIndex]) + int(header[xwdColormapIndex])*xwdColormapBytes
	if offset > len(data) {
		return nil, fmt.Errorf("decode xwd: pixels start at %d of %d bytes: %w", offset, len(data), ErrUnsupportedImage)
	}
	return paint(header, data[offset:])
}

func paint(
	header [xwdHeaderWords]uint32,
	pixels []byte,
) (
	decoded image.Image,
	err error,
) {
	width, height := int(header[xwdWidthIndex]), int(header[xwdHeightIndex])
	stride := int(header[xwdLineIndex])
	size := int(header[xwdBitsIndex]) / bitsPerByte
	if stride < width*size || len(pixels) < stride*height {
		return nil, fmt.Errorf("decode xwd: %dx%d in %d bytes: %w", width, height, len(pixels), ErrUnsupportedImage)
	}
	read := leastSignificantFirst
	if header[xwdByteOrderIndex] == xwdMostSignificant {
		read = mostSignificantFirst
	}
	canvas := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			value := read(pixels[y*stride+x*size:][:size])
			canvas.SetRGBA(x, y, color.RGBA{
				R: channel(value, header[xwdRedIndex]),
				G: channel(value, header[xwdGreenIndex]),
				B: channel(value, header[xwdBlueIndex]),
				A: channelMax,
			})
		}
	}
	return canvas, nil
}

func channel(
	value uint32,
	mask uint32,
) uint8 {
	return uint8(((value & mask) >> bits.TrailingZeros32(mask)) & channelMax)
}

func leastSignificantFirst(
	raw []byte,
) (
	value uint32,
) {
	for index := range raw {
		value |= uint32(raw[index]) << (bitsPerByte * index)
	}
	return value
}

func mostSignificantFirst(
	raw []byte,
) (
	value uint32,
) {
	for _, next := range raw {
		value = value<<bitsPerByte | uint32(next)
	}
	return value
}

func output(
	ctx context.Context,
	cmd *exec.Cmd,
) (
	stdout []byte,
	err error,
) {
	var captured bytes.Buffer
	cmd.Stdout = &captured
	if err = cmd.Start(); err != nil {
		return nil, err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err = <-done:
		return captured.Bytes(), err
	case <-ctx.Done():
		return nil, errors.Join(context.Cause(ctx), cmd.Process.Kill(), <-done)
	}
}
