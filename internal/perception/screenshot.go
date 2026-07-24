package perception

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"os/exec"
	"time"
)

// Screenshot holds a captured screen image along with metadata.
type Screenshot struct {
	Width     int
	Height    int
	Base64    string // JPEG, base64-encoded for LLM vision payloads
	CapturedAt time.Time
}

// ScreenCapture handles screen capture for X11 or Wayland.
type ScreenCapture struct {
	displayServer string
	maxWidth      int
}

// NewScreenCapture creates a ScreenCapture for the given display server.
// displayServer must be "x11" or "wayland".
func NewScreenCapture(displayServer string, maxWidth int) *ScreenCapture {
	return &ScreenCapture{
		displayServer: displayServer,
		maxWidth:      maxWidth,
	}
}

// Capture takes a screenshot, resizes it to maxWidth, and returns it
// encoded as a base64 JPEG (suitable for vision LLM payloads).
func (sc *ScreenCapture) Capture(ctx context.Context) (*Screenshot, error) {
	raw, err := sc.captureRaw(ctx)
	if err != nil {
		return nil, fmt.Errorf("screenshot: capture failed: %w", err)
	}

	img, err := sc.decode(raw)
	if err != nil {
		return nil, fmt.Errorf("screenshot: decode failed: %w", err)
	}

	resized := sc.resize(img, sc.maxWidth)

	b64, err := sc.encodeJPEG(resized)
	if err != nil {
		return nil, fmt.Errorf("screenshot: encode failed: %w", err)
	}

	bounds := resized.Bounds()
	return &Screenshot{
		Width:     bounds.Dx(),
		Height:    bounds.Dy(),
		Base64:    b64,
		CapturedAt: time.Now(),
	}, nil
}

// captureRaw shells out to maim (X11) or grim (Wayland) and returns raw PNG bytes.
func (sc *ScreenCapture) captureRaw(ctx context.Context) ([]byte, error) {
	var cmd *exec.Cmd
	switch sc.displayServer {
	case "wayland":
		// grim writes to stdout with -
		cmd = exec.CommandContext(ctx, "grim", "-t", "png", "-")
	default: // x11
		// maim --hidecursor outputs PNG to stdout
		cmd = exec.CommandContext(ctx, "maim", "--hidecursor", "--format=png")
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("capture command failed (%s): %w — stderr: %s",
			sc.displayServer, err, stderr.String())
	}
	return stdout.Bytes(), nil
}

// CaptureToFile writes the screenshot PNG to a temp file and returns the path.
// Caller is responsible for removing the file.
func (sc *ScreenCapture) CaptureToFile(ctx context.Context) (string, error) {
	f, err := os.CreateTemp("", "harvis-screenshot-*.png")
	if err != nil {
		return "", err
	}
	f.Close()

	var cmd *exec.Cmd
	switch sc.displayServer {
	case "wayland":
		cmd = exec.CommandContext(ctx, "grim", "-t", "png", f.Name())
	default:
		cmd = exec.CommandContext(ctx, "maim", "--hidecursor", f.Name())
	}
	if err := cmd.Run(); err != nil {
		os.Remove(f.Name())
		return "", fmt.Errorf("capture to file failed: %w", err)
	}
	return f.Name(), nil
}

// decode parses raw PNG bytes into a Go image.Image.
func (sc *ScreenCapture) decode(raw []byte) (image.Image, error) {
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	return img, nil
}

// resize scales img down proportionally so its width does not exceed maxWidth.
// If img is already within bounds, it is returned as-is.
func (sc *ScreenCapture) resize(img image.Image, maxWidth int) image.Image {
	bounds := img.Bounds()
	w := bounds.Dx()
	if w <= maxWidth {
		return img
	}

	scale := float64(maxWidth) / float64(w)
	newW := maxWidth
	newH := int(float64(bounds.Dy()) * scale)

	dst := image.NewRGBA(image.Rect(0, 0, newW, newH))
	// Nearest-neighbour resize (fast; good enough for LLM context)
	for y := 0; y < newH; y++ {
		for x := 0; x < newW; x++ {
			srcX := int(float64(x) / scale)
			srcY := int(float64(y) / scale)
			dst.Set(x, y, img.At(srcX, srcY))
		}
	}
	return dst
}

// encodeJPEG encodes an image as JPEG (quality 85) and returns base64 string.
func (sc *ScreenCapture) encodeJPEG(img image.Image) (string, error) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85}); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}
