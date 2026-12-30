package scanner

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/datamatrix"
	"github.com/makiuchi-d/gozxing/qrcode"
)

func TestScanPhotographicVariants(t *testing.T) {
	original, _, err := image.Decode(bytes.NewReader(matrixPNG(t, "010460123456789321TEST")))
	if err != nil {
		t.Fatal(err)
	}
	for _, variant := range []string{"inverted", "rotated-jpeg", "small"} {
		t.Run(variant, func(t *testing.T) {
			var out bytes.Buffer
			bounds := original.Bounds()
			img := image.NewGray(bounds)
			for y := 0; y < bounds.Dy(); y++ {
				for x := 0; x < bounds.Dx(); x++ {
					v := color.GrayModel.Convert(original.At(x, y)).(color.Gray)
					if variant == "inverted" {
						v.Y = 255 - v.Y
					}
					if variant == "rotated-jpeg" {
						img.SetGray(bounds.Dy()-y-1, x, v)
					} else {
						img.SetGray(x, y, v)
					}
				}
			}
			if variant == "small" {
				small := image.NewGray(image.Rect(0, 0, 70, 70))
				for y := 0; y < 70; y++ {
					for x := 0; x < 70; x++ {
						small.Set(x, y, original.At(x*4, y*4))
					}
				}
				if err := png.Encode(&out, small); err != nil {
					t.Fatal(err)
				}
			} else if variant == "rotated-jpeg" {
				if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: 75}); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := png.Encode(&out, img); err != nil {
					t.Fatal(err)
				}
			}
			gtin, err := DecodeGTIN(bytes.NewReader(out.Bytes()))
			if err != nil || gtin != "04601234567893" {
				t.Fatalf("GTIN %q, error %v", gtin, err)
			}
		})
	}
}

func TestScanExplainsWrongCode(t *testing.T) {
	_, err := DecodeGTIN(bytes.NewReader(matrixPNG(t, "https://example.com")))
	if !errors.Is(err, errNoGTIN) {
		t.Fatalf("want code without GTIN, got %v", err)
	}
	matrix, err := qrcode.NewQRCodeWriter().EncodeWithoutHint("https://example.com", gozxing.BarcodeFormat_QR_CODE, 280, 280)
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewGray(image.Rect(0, 0, 280, 280))
	for y := 0; y < 280; y++ {
		for x := 0; x < 280; x++ {
			value := uint8(255)
			if matrix.Get(x, y) {
				value = 0
			}
			img.SetGray(x, y, color.Gray{Y: value})
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		t.Fatal(err)
	}
	_, err = DecodeGTIN(bytes.NewReader(out.Bytes()))
	if !errors.Is(err, errQRCode) {
		t.Fatalf("want QR explanation, got %v", err)
	}
}

func TestScanImagePreservesCropAndAlpha(t *testing.T) {
	img := image.NewNRGBA(image.Rect(10, 20, 110, 120))
	img.SetNRGBA(60, 70, color.NRGBA{R: 0, G: 0, B: 0, A: 255})
	region := image.Rect(50, 60, 90, 100)
	prepared := prepareScanImage(img, region, 1600)
	if prepared.Bounds().Dx() != 80 || prepared.Bounds().Dy() != 80 {
		t.Fatal(prepared.Bounds())
	}
	if prepared.At(0, 0).(color.Gray).Y != 255 {
		t.Fatal("transparent background should be white")
	}
	if prepared.At(20, 20).(color.Gray).Y != 0 {
		t.Fatal("crop origin or scaling is incorrect")
	}
}

// Regression: the complete phone photo failed while a crop of its marking read
// correctly. Exercise the original image so local search cannot regress.
func TestScanRealPackagePhoto(t *testing.T) {
	data, err := os.ReadFile("../../testdata/dairy-marking.jpg")
	if err != nil {
		t.Fatal(err)
	}
	gtin, err := DecodeGTIN(bytes.NewReader(data))
	if err != nil || gtin != "04600605019351" {
		t.Fatalf("GTIN %q, error %v", gtin, err)
	}
}

func matrixPNG(t *testing.T, raw string) []byte {
	t.Helper()
	matrix, err := datamatrix.NewDataMatrixWriter().EncodeWithoutHint(raw, gozxing.BarcodeFormat_DATA_MATRIX, 240, 240)
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewGray(image.Rect(0, 0, 280, 280))
	for y := 0; y < 280; y++ {
		for x := 0; x < 280; x++ {
			v := uint8(255)
			if x >= 20 && y >= 20 && x < 260 && y < 260 && matrix.Get(x-20, y-20) {
				v = 0
			}
			img.SetGray(x, y, color.Gray{Y: v})
		}
	}
	var out bytes.Buffer
	if err = png.Encode(&out, img); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestExtractGTIN(t *testing.T) {
	for _, raw := range []string{"010460123456789321serial", "\x1d010460123456789321serial", "]d2010460123456789321serial", "(01)04601234567893(21)serial"} {
		got, err := extractGTIN(raw)
		if err != nil || got != "04601234567893" {
			t.Fatal(raw, got, err)
		}
	}
	for _, raw := range []string{"04601234567893", "garbage0104601234567893", "01123"} {
		if _, err := extractGTIN(raw); err == nil {
			t.Fatal("accepted", raw)
		}
	}
}
