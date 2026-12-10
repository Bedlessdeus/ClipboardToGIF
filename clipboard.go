package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/gif"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/gen2brain/beeep"
	"golang.design/x/clipboard"
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

var (
	clipboardInitOnce sync.Once
	clipboardInitErr  error
)

func convertClipboard() {
	err := convertClipboardToGIF()
	if err != nil {
		log.Printf("convert clipboard: %v", err)
		notifyConversionResult(err)
		return
	}
	notifyConversionResult(nil)
}

func convertClipboardToGIF() error {
	clipboardInitOnce.Do(func() {
		clipboardInitErr = clipboard.Init()
	})
	if clipboardInitErr != nil {
		return fmt.Errorf("initialize clipboard: %w", clipboardInitErr)
	}

	ctx := context.Background()
	gifData, err := readClipboardAsGIF(ctx)
	if err != nil {
		return err
	}
	if len(gifData) == 0 {
		return fmt.Errorf("image conversion produced an empty GIF")
	}

	return writeGIFToClipboard(ctx, gifData)
}

func gifClipboardFormat() clipboard.Format {
	if runtime.GOOS == "windows" {
		return clipboard.Register("GIF")
	}
	return clipboard.Register("image/gif")
}

func writeGIFToClipboard(ctx context.Context, gifData []byte) error {
	outputPath, err := saveGIFToTemp(gifData)
	if err != nil {
		return fmt.Errorf("save GIF for clipboard: %w", err)
	}
	fileList, err := fileURIList(outputPath)
	if err != nil {
		os.Remove(outputPath)
		return fmt.Errorf("prepare GIF file for clipboard: %w", err)
	}

	gifFormat := gifClipboardFormat()
	changed, err := clipboard.WriteAll(ctx,
		clipboard.Item{Format: gifFormat, Bytes: gifData},
		clipboard.Item{Format: clipboard.FmtImage, Bytes: gifData},
		clipboard.Item{Format: clipboard.FmtFiles, Bytes: fileList},
	)
	if err != nil {
		os.Remove(outputPath)
		return fmt.Errorf("write GIF to clipboard: %w", err)
	}
	if changed != nil {
		go func() {
			<-changed
			if err := os.Remove(outputPath); err != nil && !errors.Is(err, os.ErrNotExist) {
				log.Printf("remove temporary GIF: %v", err)
			}
		}()
	}

	written, err := clipboard.Read(ctx, gifFormat)
	if err != nil {
		return fmt.Errorf("verify GIF on clipboard: %w", err)
	}
	if !bytes.Equal(written, gifData) {
		return fmt.Errorf("verify GIF on clipboard: written data does not match")
	}
	return nil
}

func saveGIFToTemp(gifData []byte) (string, error) {
	file, err := os.CreateTemp("", "clipboardtogif-*.gif")
	if err != nil {
		return "", err
	}
	path := file.Name()
	n, writeErr := file.Write(gifData)
	closeErr := file.Close()
	if writeErr != nil {
		os.Remove(path)
		return "", writeErr
	}
	if n != len(gifData) {
		os.Remove(path)
		return "", fmt.Errorf("wrote %d of %d GIF bytes", n, len(gifData))
	}
	if closeErr != nil {
		os.Remove(path)
		return "", closeErr
	}
	return path, nil
}

func fileURIList(path string) ([]byte, error) {
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	uriPath := filepath.ToSlash(absolutePath)
	if runtime.GOOS == "windows" {
		uriPath = "/" + uriPath
	}
	uri := (&url.URL{Scheme: "file", Path: uriPath}).String()
	return []byte(uri + "\r\n"), nil
}

func notifyConversionResult(conversionErr error) {
	beeep.AppName = "Clipboard To GIF"
	message := "Clipboard image converted to GIF."
	if conversionErr != nil {
		message = fmt.Sprintf("Conversion failed: %v", conversionErr)
	}
	if err := beeep.Notify("Clipboard To GIF", message, otherTrayIcon); err != nil {
		log.Printf("send desktop notification: %v", err)
	}
}

func readClipboardAsGIF(ctx context.Context) ([]byte, error) {
	formats, err := clipboard.Formats(ctx)
	if err != nil {
		return nil, fmt.Errorf("list clipboard formats: %w", err)
	}

	reportedFormats := make([]string, 0, len(formats))
	for _, format := range formats {
		reportedFormats = append(reportedFormats, format.MIME())
	}

	var lastErr error
	if runtime.GOOS == "windows" {
		gifFormat := clipboard.Register("GIF")
		data, err := clipboard.Read(ctx, gifFormat)
		if err == nil {
			gifData, encodeErr := encodeClipboardImage(data)
			if encodeErr == nil {
				return gifData, nil
			}
			lastErr = fmt.Errorf("convert GIF to GIF: %w", encodeErr)
			reportedFormats = append(reportedFormats, "GIF")
		} else if !errors.Is(err, clipboard.ErrNoData) {
			lastErr = fmt.Errorf("read GIF from clipboard: %w", err)
			reportedFormats = append(reportedFormats, "GIF")
		}
	}

	for _, format := range formats {
		if format == clipboard.FmtFiles {
			paths, err := clipboard.ReadFiles(ctx)
			if err != nil {
				lastErr = fmt.Errorf("read clipboard file list: %w", err)
				continue
			}
			for _, path := range paths {
				gifData, err := readImageFileAsGIF(path)
				if err != nil {
					lastErr = fmt.Errorf("convert copied file %q to GIF: %w", path, err)
					continue
				}
				return gifData, nil
			}
			if len(paths) == 0 {
				lastErr = fmt.Errorf("clipboard file list is empty")
			}
			continue
		}
		if !isKnownImageMIME(format.MIME()) {
			continue
		}
		data, err := clipboard.Read(ctx, format)
		if err != nil {
			lastErr = fmt.Errorf("read %s from clipboard: %w", format.MIME(), err)
			continue
		}
		gifData, err := encodeClipboardImage(data)
		if err != nil {
			lastErr = fmt.Errorf("convert %s to GIF: %w", format.MIME(), err)
			continue
		}
		return gifData, nil
	}

	formatList := strings.Join(reportedFormats, ", ")
	if formatList == "" {
		formatList = "none"
	}
	if lastErr != nil {
		return nil, fmt.Errorf("%w (clipboard formats: %s)", lastErr, formatList)
	}
	return nil, fmt.Errorf("clipboard does not contain a supported image format (clipboard formats: %s)", formatList)
}

func readImageFileAsGIF(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return encodeClipboardImage(data)
}

func isKnownImageMIME(mime string) bool {
	switch strings.ToLower(strings.TrimSpace(mime)) {
	case "image/png", "image/x-png",
		"image/jpeg", "image/jpg", "image/pjpeg",
		"image/gif",
		"image/bmp", "image/x-ms-bmp",
		"image/tiff", "image/x-tiff",
		"image/webp":
		return true
	default:
		return false
	}
}

func encodeClipboardImage(data []byte) ([]byte, error) {
	img, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	switch format {
	case "bmp", "gif", "jpeg", "png", "tiff", "webp":
	default:
		return nil, fmt.Errorf("unsupported decoded image format %q", format)
	}

	var output bytes.Buffer
	if format == "gif" {
		animation, err := gif.DecodeAll(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("decode GIF: %w", err)
		}
		if err := gif.EncodeAll(&output, animation); err != nil {
			return nil, fmt.Errorf("encode GIF: %w", err)
		}
	} else if err := gif.Encode(&output, img, &gif.Options{NumColors: 256}); err != nil {
		return nil, fmt.Errorf("encode GIF: %w", err)
	}
	return output.Bytes(), nil
}
