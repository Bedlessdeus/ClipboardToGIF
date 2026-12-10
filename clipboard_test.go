package main

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEncodeClipboardImageToGIF(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 2, 1))
	source.Set(0, 0, color.RGBA{R: 255, A: 255})
	source.Set(1, 0, color.RGBA{B: 255, A: 255})
	var pngData bytes.Buffer
	if err := png.Encode(&pngData, source); err != nil {
		t.Fatal(err)
	}

	encoded, err := encodeClipboardImage(pngData.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := gif.Decode(bytes.NewReader(encoded))
	if err != nil {
		t.Fatalf("output is not a GIF: %v", err)
	}
	if decoded.Bounds().Dx() != 2 || decoded.Bounds().Dy() != 1 {
		t.Fatalf("unexpected GIF dimensions: %v", decoded.Bounds())
	}
}

func TestEncodeClipboardImageRejectsInvalidData(t *testing.T) {
	if _, err := encodeClipboardImage([]byte("not an image")); err == nil {
		t.Fatal("expected invalid image data to be rejected")
	}
}

func TestReadImageFileAsGIF(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 1, 1))
	source.Set(0, 0, color.RGBA{R: 255, A: 255})
	path := filepath.Join(t.TempDir(), "source.png")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, source); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	encoded, err := readImageFileAsGIF(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := gif.Decode(bytes.NewReader(encoded)); err != nil {
		t.Fatalf("copied image file was not converted to GIF: %v", err)
	}
}

func TestFileURIList(t *testing.T) {
	path := filepath.Join(t.TempDir(), "converted image.gif")
	list, err := fileURIList(path)
	if err != nil {
		t.Fatal(err)
	}
	uri, err := url.Parse(strings.TrimSpace(string(list)))
	if err != nil {
		t.Fatal(err)
	}
	if uri.Scheme != "file" || uri.Path == "" {
		t.Fatalf("unexpected file URI: %q", uri)
	}
}

func TestIsKnownImageMIME(t *testing.T) {
	for _, mime := range []string{"image/png", "image/jpeg", "image/gif", "image/tiff", "image/webp"} {
		if !isKnownImageMIME(mime) {
			t.Errorf("%q should be a supported image MIME type", mime)
		}
	}
	if isKnownImageMIME("text/plain") {
		t.Error("text/plain should not be treated as an image MIME type")
	}
}
