// Generates a synthetic test image; this is not a real product marking.
package main

import (
	"flag"
	"image"
	"image/color"
	"image/png"
	"log"
	"os"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/datamatrix"
)

func main() {
	output := flag.String("out", "demo-code.png", "output PNG path")
	flag.Parse()
	matrix, err := datamatrix.NewDataMatrixWriter().EncodeWithoutHint("010460123456789321DEMO", gozxing.BarcodeFormat_DATA_MATRIX, 360, 360)
	if err != nil {
		log.Fatal(err)
	}
	img := image.NewGray(image.Rect(0, 0, matrix.GetWidth()+80, matrix.GetHeight()+80))
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			v := uint8(255)
			if x >= 40 && y >= 40 && x < matrix.GetWidth()+40 && y < matrix.GetHeight()+40 && matrix.Get(x-40, y-40) {
				v = 0
			}
			img.SetGray(x, y, color.Gray{Y: v})
		}
	}
	f, err := os.Create(*output)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err = png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
	log.Printf("%s: синтетический код, GTIN 04601234567893", *output)
}
