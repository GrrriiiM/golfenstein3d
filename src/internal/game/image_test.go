package game

import (
	"image"
	"image/color"
	"testing"
)

func TestCropImage_WithNonZeroBoundsOrigin(t *testing.T) {
	base := image.NewNRGBA(image.Rect(0, 0, 10, 10))

	// Put a known marker color in the source at absolute position (4,5).
	want := color.NRGBA{R: 12, G: 34, B: 56, A: 255}
	base.SetNRGBA(4, 5, want)

	// Create a subimage whose Bounds().Min is not (0,0): min=(2,3), max=(8,9).
	sub := base.SubImage(image.Rect(2, 3, 8, 9))

	// Crop using local coordinates inside the subimage.
	// Local (2,2) maps to absolute (4,5) in base.
	cropped := cropImage(sub, 2, 2, 3, 3)

	if cropped.Bounds().Dx() != 1 || cropped.Bounds().Dy() != 1 {
		t.Fatalf("unexpected crop size: got %dx%d, want 1x1", cropped.Bounds().Dx(), cropped.Bounds().Dy())
	}

	r, g, b, a := cropped.At(cropped.Bounds().Min.X, cropped.Bounds().Min.Y).RGBA()
	got := color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}
	if got != want {
		t.Fatalf("unexpected cropped pixel: got %#v, want %#v", got, want)
	}
}
