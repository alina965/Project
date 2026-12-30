package scanner

import (
	"bytes"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"regexp"
	"strings"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/datamatrix"
	"github.com/makiuchi-d/gozxing/qrcode"
)

var gs1Pattern = regexp.MustCompile(`^(?:01|\(01\))([0-9]{14})`)
var errFormat = errors.New("Выберите фото в JPG или PNG")
var errUnreadable = errors.New("Не удалось прочитать код")
var errNoGTIN = errors.New("Код прочитан, но номер товара не найден. Сфотографируйте код «Честный знак» на упаковке")
var errQRCode = errors.New("На фото обычный QR-код. Сфотографируйте код «Честный знак» на упаковке")

const MaxPhotoBytes = 10 << 20

func extractGTIN(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "]d2")
	raw = strings.TrimLeft(raw, "\x1d")
	match := gs1Pattern.FindStringSubmatch(raw)
	if len(match) < 2 {
		return "", errNoGTIN
	}
	return match[1], nil
}
func DecodeGTIN(reader io.Reader) (string, error) {
	data, err := io.ReadAll(io.LimitReader(reader, MaxPhotoBytes+1))
	if err != nil {
		return "", errUnreadable
	}
	if len(data) > MaxPhotoBytes {
		return "", errors.New("Фото слишком большое. Максимум 10 МБ")
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "jpeg" && format != "png") {
		return "", errFormat
	}
	if config.Width > 12000 || config.Height > 12000 || int64(config.Width)*int64(config.Height) > 25000000 {
		return "", errors.New("Фото слишком большое. Максимум 25 мегапикселей")
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", errUnreadable
	}
	// TRY_HARDER is ignored by gozxing's Data Matrix reader. Try real alternatives:
	// local/global thresholding, inverted print, pure symbols, rotations and scales.
	var primary gozxing.LuminanceSource
	for index, region := range scanRegions(img.Bounds()) {
		limits := []int{1600}
		if index == 0 && max(region.Dx(), region.Dy()) > 1600 {
			limits = append(limits, 3000)
		}
		for _, limit := range limits {
			prepared := prepareScanImage(img, region, limit)
			source := gozxing.NewLuminanceSourceFromImage(prepared)
			if primary == nil {
				primary = source
			}
			if text, found := readDataMatrix(source); found {
				return extractGTIN(text)
			}
		}
	}
	// Diagnose QR separately, without treating receipt/payment codes as products.
	bitmap, err := gozxing.NewBinaryBitmap(gozxing.NewHybridBinarizer(primary))
	if err == nil {
		if _, err := qrcode.NewQRCodeReader().Decode(bitmap, nil); err == nil {
			return "", errQRCode
		}
	}
	return "", errUnreadable
}

func readDataMatrix(source gozxing.LuminanceSource) (string, bool) {
	reader := datamatrix.NewDataMatrixReader()
	pure := map[gozxing.DecodeHintType]interface{}{gozxing.DecodeHintType_PURE_BARCODE: true}
	for rotation := 0; rotation < 4; rotation++ {
		for _, candidate := range []gozxing.LuminanceSource{source, source.Invert()} {
			for _, binarizer := range []gozxing.Binarizer{gozxing.NewHybridBinarizer(candidate), gozxing.NewGlobalHistgramBinarizer(candidate)} {
				bitmap, err := gozxing.NewBinaryBitmap(binarizer)
				if err != nil {
					continue
				}
				for _, hints := range []map[gozxing.DecodeHintType]interface{}{nil, pure} {
					if result, err := reader.Decode(bitmap, hints); err == nil {
						return result.GetText(), true
					}
				}
			}
		}
		rotated, err := source.RotateCounterClockwise()
		if err != nil {
			break
		}
		source = rotated
	}
	return "", false
}

func scanRegions(bounds image.Rectangle) []image.Rectangle {
	regions := []image.Rectangle{bounds}
	for _, percent := range []int{75, 50} {
		width, height := bounds.Dx()*percent/100, bounds.Dy()*percent/100
		if width < 32 || height < 32 {
			continue
		}
		left, top := bounds.Min.X+(bounds.Dx()-width)/2, bounds.Min.Y+(bounds.Dy()-height)/2
		regions = append(regions, image.Rect(left, top, left+width, top+height))
	}
	// The detector searches outwards from the image centre. On a whole-package
	// photo it can lock onto artwork instead of a marking near the edge.
	// Overlapping local windows give off-centre symbols their own search origin.
	xPositions, yPositions := []int{25, 50, 75}, []int{20, 40, 60, 80}
	if bounds.Dx() > bounds.Dy() {
		xPositions, yPositions = yPositions, xPositions
	}
	side := min(bounds.Dx(), bounds.Dy()) * 2 / 5
	if side >= 64 {
		for _, y := range yPositions {
			for _, x := range xPositions {
				left := bounds.Min.X + bounds.Dx()*x/100 - side/2
				top := bounds.Min.Y + bounds.Dy()*y/100 - side/2
				regions = append(regions, image.Rect(left, top, left+side, top+side).Intersect(bounds))
			}
		}
	}
	return regions
}

// Limit expensive decoding of phone photos and enlarge very small code images.
func prepareScanImage(img image.Image, region image.Rectangle, limit int) image.Image {
	longest := max(region.Dx(), region.Dy())
	width, height := region.Dx(), region.Dy()
	if longest > limit {
		width, height = max(1, width*limit/longest), max(1, height*limit/longest)
	}
	if longest < 500 {
		width, height = width*2, height*2
	}
	gray := image.NewGray(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			r, g, b, a := img.At(region.Min.X+x*region.Dx()/width, region.Min.Y+y*region.Dy()/height).RGBA()
			// RGBA returns premultiplied channels; composite transparent pixels on white.
			lum := (r+2*g+b)/(4*257) + (65535-a)/257
			gray.Pix[y*gray.Stride+x] = uint8(min(lum, 255))
		}
	}
	return gray
}
