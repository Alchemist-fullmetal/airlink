package main

import (
	"errors"
	"image"
)

// Copy from pitched BGRA staging memory directly into bounded, scaled JPEG input.
// Native orientation is validated before this function; no full-size CPU copy.
func scaledBGRA(src []byte, pitch, sw, sh, maxWidth int) (*image.RGBA, error) {
	return scaledBGRAInto(nil, src, pitch, sw, sh, maxWidth)
}

// dst is an epoch-owned scratch image; the capture slot excludes concurrent readers.
func scaledBGRAInto(dst *image.RGBA, src []byte, pitch, sw, sh, maxWidth int) (*image.RGBA, error) {
	if sw < 1 || sh < 1 || sw > 8192 || sh > 8192 || pitch < sw*4 || pitch > 65536 || sh > len(src)/pitch || maxWidth < 1 || maxWidth > 1920 {
		return nil, errors.New("invalid surface")
	}
	w, h := sw, sh
	if w > maxWidth {
		h = h * maxWidth / w
		w = maxWidth
	}
	if h > 1080 {
		w = w * 1080 / h
		h = 1080
	}
	if w < 1 || h < 1 {
		return nil, errors.New("invalid scale")
	}
	out := dst
	if out == nil || out.Rect != image.Rect(0, 0, w, h) {
		out = image.NewRGBA(image.Rect(0, 0, w, h))
	}
	var xoff [1920]int
	for x := 0; x < w; x++ {
		xoff[x] = (x * sw / w) * 4
	}
	for y := 0; y < h; y++ {
		row := src[y*sh/h*pitch:][:sw*4]
		line := out.Pix[y*out.Stride:][:w*4]
		for x := 0; x < w; x++ {
			p := xoff[x]
			q := x * 4
			line[q], line[q+1], line[q+2], line[q+3] = row[p+2], row[p+1], row[p], 255
		}
	}
	return out, nil
}
func marker(im *image.RGBA, cx, cy int) {
	if cx < 0 || cy < 0 {
		return
	}
	w, h := im.Rect.Dx(), im.Rect.Dy()
	for y := 0; y < 17 && cy+y < h; y++ {
		for x := 0; x <= y/2 && x < 9 && cx+x < w; x++ {
			i := (cy+y)*im.Stride + (cx+x)*4
			v := byte(255)
			if x == 0 || x == y/2 || y == 16 {
				v = 0
			}
			im.Pix[i], im.Pix[i+1], im.Pix[i+2], im.Pix[i+3] = v, v, v, 255
		}
	}
}
