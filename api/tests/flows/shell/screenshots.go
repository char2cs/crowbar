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
)

type Screenshots struct {
	xwd     string
	display string
}

func NewScreenshots(
	xwd string,
	display string,
) Screenshots {
	return Screenshots{xwd: xwd, display: display}
}

func (s Screenshots) Screenshot(
	ctx context.Context,
) (
	encoded []byte,
	err error,
) {
	args := []string{"-root", "-silent"}
	if s.display != "" {
		args = append(args, "-display", s.display)
	}
	raw, err := output(ctx, &exec.Cmd{Path: s.xwd, Args: append([]string{s.xwd}, args...)})
	if err != nil {
		return nil, fmt.Errorf("screenshot: capture root: %w", err)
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
