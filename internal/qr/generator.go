package qr

import (
	"bytes"
	"image"
	"image/draw"
	"image/png"
	"io"
	"image/color"

	"github.com/skip2/go-qrcode"
	xdraw "golang.org/x/image/draw"
)

// Generate creates a QR code with optional logo
func Generate(text string, size int, logoReader io.Reader) ([]byte, error) {
	q, err := qrcode.New(text, qrcode.Highest)
	if err != nil {
		return nil, err
	}
	q.DisableBorder = false
	qrPNG, err := q.PNG(size)
	if err != nil {
		return nil, err
	}

	if logoReader == nil {
		return qrPNG, nil
	}

	// decode QR
	qrImg, err := png.Decode(bytes.NewReader(qrPNG))
	if err != nil {
		return qrPNG, nil
	}

	// decode logo
	logoImg, _, err := image.Decode(logoReader)
	if err != nil {
		return qrPNG, nil
	}

	// prepare canvas
	bounds := qrImg.Bounds()
	out := image.NewRGBA(bounds)
	draw.Draw(out, bounds, qrImg, bounds.Min, draw.Src)

	// resize logo (~20% of QR)
	maxW := bounds.Dx() / 4
	maxH := bounds.Dy() / 4
	logoBounds := logoImg.Bounds()

	resized := image.NewRGBA(image.Rect(0, 0, maxW, maxH))
	xdraw.CatmullRom.Scale(resized, resized.Bounds(), logoImg, logoBounds, draw.Over, nil)

	// center position
	x := (bounds.Dx() - maxW) / 2
	y := (bounds.Dy() - maxH) / 2
	draw.Draw(out, image.Rect(x, y, x+maxW, y+maxH), resized, image.Point{}, draw.Over)

	// encode PNG
	buf := new(bytes.Buffer)
	if err := png.Encode(buf, out); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// GenerateWithLogo creates a QR code with an optional centered logo.
func GenerateWithLogo(text string, size int, logoReader io.Reader) ([]byte, error) {
	// Generate base QR
	q, err := qrcode.New(text, qrcode.Highest)
	if err != nil {
		return nil, err
	}
	q.DisableBorder = false
	qrPNG, err := q.PNG(size)
	if err != nil {
		return nil, err
	}

	// If no logo, return the QR directly
	if logoReader == nil {
		return qrPNG, nil
	}

	// Decode QR image
	qrImg, err := png.Decode(bytes.NewReader(qrPNG))
	if err != nil {
		return qrPNG, nil
	}

	// Decode logo image
	logoImg, _, err := image.Decode(logoReader)
	if err != nil {
		return qrPNG, nil
	}

	// Prepare new canvas
	bounds := qrImg.Bounds()
	out := image.NewRGBA(bounds)
	draw.Draw(out, bounds, qrImg, image.Point{}, draw.Src)

	// Resize logo (~25% of QR size)
	logoSize := bounds.Dx() / 4
	resizedLogo := image.NewRGBA(image.Rect(0, 0, logoSize, logoSize))
	xdraw.CatmullRom.Scale(resizedLogo, resizedLogo.Bounds(), logoImg, logoImg.Bounds(), draw.Over, nil)

	// Create white background behind logo
	bgPadding := int(float64(logoSize) * 0.15)
	bgRect := image.Rect(0, 0, logoSize+bgPadding, logoSize+bgPadding)
	bgImg := image.NewRGBA(bgRect)
	draw.Draw(bgImg, bgImg.Bounds(), &image.Uniform{color.White}, image.Point{}, draw.Src)

	// Center logo inside white background
	offsetX := (bgImg.Bounds().Dx() - logoSize) / 2
	offsetY := (bgImg.Bounds().Dy() - logoSize) / 2
	draw.Draw(bgImg, image.Rect(offsetX, offsetY, offsetX+logoSize, offsetY+logoSize), resizedLogo, image.Point{}, draw.Over)

	// Center background+logo in QR
	x := (bounds.Dx() - bgImg.Bounds().Dx()) / 2
	y := (bounds.Dy() - bgImg.Bounds().Dy()) / 2
	draw.Draw(out, image.Rect(x, y, x+bgImg.Bounds().Dx(), y+bgImg.Bounds().Dy()), bgImg, image.Point{}, draw.Over)

	// Encode final QR
	buf := new(bytes.Buffer)
	if err := png.Encode(buf, out); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}