package processing

import (
	"image"
	"image/color"
	"image/jpeg"
	"log/slog"
	"os"

	"github.com/nfnt/resize"
)

func ReadImage(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	img, _, err := image.Decode(file)
	if err != nil {
		slog.Error("error decoding image", err)
		panic(err)
	}
	return img, err
}

func WriteImage(path string, img image.Image) error {
	file, err := os.Create(path)
	if err != nil {
		slog.Error("error writing image", err)
		return err
	}
	defer file.Close()
	err = jpeg.Encode(file, img, nil)
	if err != nil {
		slog.Error("error encoding image", err)
		return err
	}
	return nil
}

func Grayscale(img image.Image) image.Image {
	// create new grayscale image

	bounds := img.Bounds()
	grayImg := image.NewGray(bounds)

	// convert each pixel to grayscale
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			originalPixel := img.At(x, y)
			grayPixel := color.GrayModel.Convert(originalPixel)
			grayImg.Set(x, y, grayPixel)
		}
	}
	return grayImg
}

func Resize(img image.Image) image.Image {
	newWidth := uint(500)
	newHeight := uint(500)
	resizedImg := resize.Resize(newWidth, newHeight, img, resize.Lanczos3)
	return resizedImg

}
