package qr

import (
	"bytes"
	"image"
	"image/draw"
	"image/png"
	"io"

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
