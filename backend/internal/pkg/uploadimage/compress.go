// Package uploadimage compresses embedded image inputs before forwarding them.
package uploadimage

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"sync"

	_ "golang.org/x/image/webp"
)

// Bound decoded memory independently of the (usually much smaller) wire size.
const maxPixels = 24_000_000

var encoder sync.Mutex

// Smaller returns a replacement only when it saves bytes at the original dimensions.
func Smaller(data []byte) ([]byte, string) {
	cfg, kind, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > maxPixels/cfg.Height {
		return nil, ""
	}
	switch kind {
	case "jpeg", "gif":
	case "png":
		if bytes.Contains(data, []byte("acTL")) || bytes.Contains(data, []byte("eXIf")) || bytes.Contains(data, []byte("iCCP")) {
			return nil, ""
		}
	case "webp":
		// VP8X flags for ICC, EXIF and animation.
		if len(data) > 20 && string(data[12:16]) == "VP8X" && data[20]&0x2a != 0 {
			return nil, ""
		}
	default:
		return nil, ""
	}
	encoder.Lock()
	defer encoder.Unlock()
	reader := bytes.NewReader(data)
	var img image.Image
	if kind == "gif" {
		img, err = gif.Decode(reader)
		// Decode reads one frame. A static, full-canvas image ends at the trailer.
		if err != nil || reader.Len() != 1 || data[len(data)-1] != 0x3b || img.Bounds() != image.Rect(0, 0, cfg.Width, cfg.Height) {
			return nil, ""
		}
	} else {
		img, _, err = image.Decode(reader)
	}
	if err != nil {
		return nil, ""
	}
	var out bytes.Buffer
	var lossless []byte
	opacity, ok := img.(interface{ Opaque() bool })
	opaque := ok && opacity.Opaque()
	if !opaque || kind == "png" {
		if err := png.Encode(&out, img); err == nil && out.Len() < len(data) {
			lossless = out.Bytes()
		}
		if !opaque {
			return lossless, "image/png"
		}
		out = bytes.Buffer{}
	}
	if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: 82}); err != nil || out.Len() >= len(data) {
		return lossless, "image/png"
	}
	result := out.Bytes()
	if kind == "jpeg" {
		// Retain EXIF orientation and ICC profiles from the original JPEG.
		meta := jpegDisplayMetadata(data)
		if len(meta)-2+len(result) >= len(data) {
			return nil, ""
		}
		if len(meta) > 2 {
			result = append(meta, result[2:]...)
		}
	}
	if len(lossless) > 0 && len(result) >= len(lossless)*9/10 {
		return lossless, "image/png"
	}
	return result, "image/jpeg"
}

// The first two bytes are the SOI marker, followed by the application segments.
func jpegDisplayMetadata(data []byte) []byte {
	meta := append([]byte(nil), data[:2]...)
	for i := 2; i+4 <= len(data) && data[i] == 0xff; {
		marker := data[i+1]
		if marker == 0xda || marker == 0xd9 {
			break
		}
		if marker == 0xff {
			i++
			continue
		}
		n := int(binary.BigEndian.Uint16(data[i+2:]))
		if n < 2 || n > len(data)-i-2 {
			break
		}
		end := i + 2 + n
		if marker == 0xe1 || marker == 0xe2 {
			meta = append(meta, data[i:end]...)
		}
		i = end
	}
	return meta
}
