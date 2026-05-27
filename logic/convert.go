package logic

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"strings"

	"github.com/chai2010/webp"
	"golang.org/x/image/draw"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/webp"
)

// decodeBase64Image strips the data URL prefix and decodes a base64-encoded image.
// Supports JPEG, PNG, GIF, WebP, and BMP formats.
func decodeBase64Image(base64Image string) (image.Image, error) {
	data := base64Image
	if idx := strings.Index(base64Image, "base64,"); idx != -1 {
		data = base64Image[idx+7:]
	}

	imgBytes, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return nil, fmt.Errorf("base64解码失败: %w", err)
	}

	img, _, err := image.Decode(bytes.NewReader(imgBytes))
	if err != nil {
		return nil, fmt.Errorf("图片解码失败: %w", err)
	}

	return img, nil
}

// ConvertToJPG converts a base64-encoded image to JPEG format.
// base64Image can be a raw base64 string or a data URL (data:image/...;base64,...).
// quality ranges from 1 (worst) to 100 (best).
// Returns a base64 data URL of the converted JPEG image.
func ConvertToJPG(base64Image string, quality int) (string, error) {
	img, err := decodeBase64Image(base64Image)
	if err != nil {
		return "", err
	}

	if quality < 1 {
		quality = 1
	}
	if quality > 100 {
		quality = 100
	}

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
		return "", fmt.Errorf("JPEG编码失败: %w", err)
	}

	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

// ConvertToPNG converts a base64-encoded image to PNG format.
func ConvertToPNG(base64Image string) (string, error) {
	img, err := decodeBase64Image(base64Image)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return "", fmt.Errorf("PNG编码失败: %w", err)
	}

	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

// ConvertToGIF converts a base64-encoded image to GIF format.
func ConvertToGIF(base64Image string) (string, error) {
	img, err := decodeBase64Image(base64Image)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := gif.Encode(&buf, img, nil); err != nil {
		return "", fmt.Errorf("GIF编码失败: %w", err)
	}

	return "data:image/gif;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

// ConvertToICO converts a base64-encoded image to ICO format at the given square size.
// Common sizes: 16, 32, 48, 64, 128, 256.
func ConvertToICO(base64Image string, size int) (string, error) {
	img, err := decodeBase64Image(base64Image)
	if err != nil {
		return "", err
	}

	// Resize to square
	resized := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.BiLinear.Scale(resized, resized.Bounds(), img, img.Bounds(), draw.Over, nil)

	// Build BMP DIB for the ICO image data.
	// BITMAPINFOHEADER + XOR mask (BGRA, bottom-up) + AND mask (zeroed for 32bpp).
	var dib bytes.Buffer

	binary.Write(&dib, binary.LittleEndian, uint32(40))
	binary.Write(&dib, binary.LittleEndian, int32(size))
	binary.Write(&dib, binary.LittleEndian, int32(size*2))
	binary.Write(&dib, binary.LittleEndian, uint16(1))
	binary.Write(&dib, binary.LittleEndian, uint16(32))
	binary.Write(&dib, binary.LittleEndian, uint32(0))
	binary.Write(&dib, binary.LittleEndian, uint32(0))
	binary.Write(&dib, binary.LittleEndian, int32(0))
	binary.Write(&dib, binary.LittleEndian, int32(0))
	binary.Write(&dib, binary.LittleEndian, uint32(0))
	binary.Write(&dib, binary.LittleEndian, uint32(0))

	for y := size - 1; y >= 0; y-- {
		for x := 0; x < size; x++ {
			r, g, b, a := resized.At(x, y).RGBA()
			dib.WriteByte(byte(b >> 8))
			dib.WriteByte(byte(g >> 8))
			dib.WriteByte(byte(r >> 8))
			dib.WriteByte(byte(a >> 8))
		}
	}

	andRowBytes := ((size + 31) / 32) * 4
	dib.Write(make([]byte, andRowBytes*size))

	dibData := dib.Bytes()

	// ICO container
	var ico bytes.Buffer
	imageOffset := uint32(6 + 16)

	binary.Write(&ico, binary.LittleEndian, uint16(0))
	binary.Write(&ico, binary.LittleEndian, uint16(1))
	binary.Write(&ico, binary.LittleEndian, uint16(1))

	w := uint8(size)
	if size >= 256 {
		w = 0
	}
	ico.WriteByte(w)
	ico.WriteByte(w)
	ico.WriteByte(0)
	ico.WriteByte(0)
	binary.Write(&ico, binary.LittleEndian, uint16(1))
	binary.Write(&ico, binary.LittleEndian, uint16(32))
	binary.Write(&ico, binary.LittleEndian, uint32(len(dibData)))
	binary.Write(&ico, binary.LittleEndian, imageOffset)

	ico.Write(dibData)

	return "data:image/x-icon;base64," + base64.StdEncoding.EncodeToString(ico.Bytes()), nil
}

// ConvertToBMP converts a base64-encoded image to 24-bit BMP format.
func ConvertToBMP(base64Image string) (string, error) {
	img, err := decodeBase64Image(base64Image)
	if err != nil {
		return "", err
	}

	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()

	// Ensure RGBA for consistent pixel access
	rgba := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			rgba.Set(x, y, img.At(x, y))
		}
	}

	// BMP row size is padded to 4-byte boundary
	rowSize := ((w*3 + 3) / 4) * 4
	pixelDataSize := rowSize * h
	fileSize := 14 + 40 + pixelDataSize

	var buf bytes.Buffer

	// BITMAPFILEHEADER (14 bytes)
	buf.WriteString("BM")                                  // bfType
	binary.Write(&buf, binary.LittleEndian, uint32(fileSize)) // bfSize
	binary.Write(&buf, binary.LittleEndian, uint16(0))     // bfReserved1
	binary.Write(&buf, binary.LittleEndian, uint16(0))     // bfReserved2
	binary.Write(&buf, binary.LittleEndian, uint32(54))    // bfOffBits = 14+40

	// BITMAPINFOHEADER (40 bytes)
	binary.Write(&buf, binary.LittleEndian, uint32(40))    // biSize
	binary.Write(&buf, binary.LittleEndian, int32(w))      // biWidth
	binary.Write(&buf, binary.LittleEndian, int32(h))      // biHeight (positive = bottom-up)
	binary.Write(&buf, binary.LittleEndian, uint16(1))     // biPlanes
	binary.Write(&buf, binary.LittleEndian, uint16(24))    // biBitCount
	binary.Write(&buf, binary.LittleEndian, uint32(0))     // biCompression: BI_RGB
	binary.Write(&buf, binary.LittleEndian, uint32(0))     // biSizeImage
	binary.Write(&buf, binary.LittleEndian, int32(2835))   // biXPelsPerMeter (72 DPI)
	binary.Write(&buf, binary.LittleEndian, int32(2835))   // biYPelsPerMeter (72 DPI)
	binary.Write(&buf, binary.LittleEndian, uint32(0))     // biClrUsed
	binary.Write(&buf, binary.LittleEndian, uint32(0))     // biClrImportant

	// Pixel data: BGR, bottom-up
	padding := make([]byte, rowSize-w*3)
	for y := h - 1; y >= 0; y-- {
		for x := 0; x < w; x++ {
			r, g, b, _ := rgba.At(x, y).RGBA()
			buf.WriteByte(byte(b >> 8))
			buf.WriteByte(byte(g >> 8))
			buf.WriteByte(byte(r >> 8))
		}
		buf.Write(padding)
	}

	return "data:image/bmp;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

// ConvertToSVG wraps a base64-encoded raster image inside an SVG document.
// The original image is re-encoded as PNG and embedded as a base64 data URL.
func ConvertToSVG(base64Image string) (string, error) {
	img, err := decodeBase64Image(base64Image)
	if err != nil {
		return "", err
	}

	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()

	// Encode image as PNG for embedding
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, img); err != nil {
		return "", fmt.Errorf("PNG编码失败: %w", err)
	}
	pngData := base64.StdEncoding.EncodeToString(pngBuf.Bytes())

	// Build SVG document with embedded image
	svg := fmt.Sprintf(
		`<?xml version="1.0" encoding="UTF-8"?>`+
			`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" `+
			`width="%d" height="%d" viewBox="0 0 %d %d">`+
			`<image width="%d" height="%d" xlink:href="data:image/png;base64,%s"/>`+
			`</svg>`,
		w, h, w, h, w, h, pngData,
	)

	return "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(svg)), nil
}

// ConvertToWebP converts a base64-encoded image to WebP format.
// quality ranges from 1 (worst) to 100 (best).
func ConvertToWebP(base64Image string, quality int) (string, error) {
	img, err := decodeBase64Image(base64Image)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := webp.Encode(&buf, img, &webp.Options{Quality: float32(quality)}); err != nil {
		return "", fmt.Errorf("WebP编码失败: %w", err)
	}

	return "data:image/webp;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

// ImageToBase64 extracts the raw base64 string from a data URL.
// Input can be a data URL (data:image/...;base64,...) or already-raw base64.
func ImageToBase64(base64Image string) (string, error) {
	data := base64Image
	if idx := strings.Index(base64Image, "base64,"); idx != -1 {
		data = base64Image[idx+7:]
	}

	// Validate that the data decodes correctly
	if _, err := base64.StdEncoding.DecodeString(data); err != nil {
		return "", fmt.Errorf("base64解码失败: %w", err)
	}

	return data, nil
}

// Base64ToImage validates a base64 string (raw or data URL) and returns a standardized data URL.
// If the input is already a valid data URL, it returns it as-is.
// If the input is raw base64, it wraps it with a detected MIME type prefix.
func Base64ToImage(base64String string) (string, error) {
	// If already a data URL, validate the image
	if strings.HasPrefix(base64String, "data:image/") {
		_, err := decodeBase64Image(base64String)
		if err != nil {
			return "", err
		}
		return base64String, nil
	}

	// Raw base64: decode and re-encode to ensure validity
	data := base64String
	if idx := strings.Index(base64String, "base64,"); idx != -1 {
		data = base64String[idx+7:]
	}

	imgBytes, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return "", fmt.Errorf("base64解码失败: %w", err)
	}

	img, _, err := image.Decode(bytes.NewReader(imgBytes))
	if err != nil {
		return "", fmt.Errorf("无效的图片数据: %w", err)
	}

	// Re-encode as PNG for safe round-trip
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return "", fmt.Errorf("PNG编码失败: %w", err)
	}

	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

// CompressToSize compresses a base64-encoded image to approximately the target size in KB.
// Uses iterative JPEG compression with binary search on quality.
// Returns the compressed image as a base64 data URL.
func CompressToSize(base64Image string, targetKB int) (string, error) {
	img, err := decodeBase64Image(base64Image)
	if err != nil {
		return "", err
	}

	targetBytes := targetKB * 1024

	// Binary search on JPEG quality (1-100) to approach target size
	low, high := 1, 100
	var bestResult string
	var bestEncodedLen int

	for low <= high {
		mid := (low + high) / 2

		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: mid}); err != nil {
			return "", fmt.Errorf("JPEG编码失败: %w", err)
		}

		result := "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
		encodedLen := len(result)

		// Keep the best result that doesn't exceed target
		if encodedLen <= targetBytes {
			if encodedLen > bestEncodedLen {
				bestEncodedLen = encodedLen
				bestResult = result
			}
			// Try higher quality to get closer to target
			low = mid + 1
		} else {
			// Too big, lower quality
			high = mid - 1
		}
	}

	// If no result was under target, use the lowest quality
	if bestResult == "" {
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 1}); err != nil {
			return "", fmt.Errorf("JPEG编码失败: %w", err)
		}
		bestResult = "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
	}

	return bestResult, nil
}

// CropImage crops a base64-encoded image to the specified rectangle.
// x, y: top-left corner of the crop region (relative to the image).
// width, height: dimensions of the crop region.
// Returns the cropped image as a PNG base64 data URL.
func CropImage(base64Image string, x int, y int, width int, height int) (string, error) {
	img, err := decodeBase64Image(base64Image)
	if err != nil {
		return "", err
	}

	bounds := img.Bounds()

	// Validate crop region
	if x < bounds.Min.X || y < bounds.Min.Y ||
		x+width > bounds.Max.X || y+height > bounds.Max.Y ||
		width <= 0 || height <= 0 {
		return "", fmt.Errorf("裁剪区域超出图片范围 (图片尺寸: %dx%d, 裁剪区域: x=%d y=%d w=%d h=%d)",
			bounds.Dx(), bounds.Dy(), x, y, width, height)
	}

	// Create cropped image
	cropRect := image.Rect(x, y, x+width, y+height)
	cropped := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(cropped, cropped.Bounds(), img, cropRect.Min, draw.Src)

	var buf bytes.Buffer
	if err := png.Encode(&buf, cropped); err != nil {
		return "", fmt.Errorf("PNG编码失败: %w", err)
	}

	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}
