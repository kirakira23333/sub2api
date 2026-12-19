package uploadimage

import (
	"bytes"
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/tidwall/gjson"
)

// JSON edits image inputs. Keep the rest of the request byte-for-byte,
// including tool definitions, message text and numeric values.
func JSON(ctx context.Context, body []byte, client *http.Client) []byte {
	if !bytes.Contains(body, []byte("image")) && !bytes.Contains(body, []byte("inlineData")) && !bytes.Contains(body, []byte("inline_data")) {
		return body
	}
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	remaining := int64(32 << 20)
	fetches := 0
	type edit struct {
		field gjson.Result
		value string
	}
	var edits []edit
	smaller := func(value, media string) (string, string) {
		var bin []byte
		if media == "" && (strings.HasPrefix(value, "https://") || strings.HasPrefix(value, "http://")) {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, value, nil)
			if err != nil || req.URL.User != nil || remaining <= 0 || fetches >= 16 {
				return "", ""
			}
			fetches++
			resp, err := client.Do(req)
			if err != nil {
				return "", ""
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode != http.StatusOK || resp.ContentLength > remaining {
				return "", ""
			}
			bin, err = io.ReadAll(io.LimitReader(resp.Body, remaining+1))
			remaining -= int64(len(bin))
			if err != nil || remaining < 0 {
				return "", ""
			}
		} else {
			if media == "" {
				header, payload, ok := strings.Cut(value, ",")
				if !ok || !strings.HasPrefix(header, "data:image/") || !strings.HasSuffix(header, ";base64") {
					return "", ""
				}
				value = payload
			} else if !strings.HasPrefix(media, "image/") {
				return "", ""
			}
			var err error
			bin, err = base64.StdEncoding.DecodeString(value)
			if err != nil {
				return "", ""
			}
		}
		smaller, format := Smaller(bin)
		if smaller == nil {
			return "", ""
		}
		return base64.StdEncoding.EncodeToString(smaller), format
	}
	dataURL := func(v gjson.Result) {
		if v.Type != gjson.String {
			return
		}
		if encoded, format := smaller(v.Str, ""); encoded != "" {
			edits = append(edits, edit{v, strconv.Quote("data:" + format + ";base64," + encoded)})
		}
	}
	inline := func(data, mime gjson.Result) {
		if !strings.HasPrefix(mime.Str, "image/") {
			return
		}
		if encoded, format := smaller(data.Str, mime.Str); encoded != "" {
			edits = append(edits, edit{data, strconv.Quote(encoded)}, edit{mime, strconv.Quote(format)})
		}
	}
	var visit func(gjson.Result)
	visit = func(node gjson.Result) {
		if node.Type != gjson.JSON {
			return
		}
		node.ForEach(func(key, v gjson.Result) bool {
			if node.IsArray() {
				visit(v)
				return true
			}
			switch key.Str {
			case "input", "messages", "content", "contents", "parts", "output", "response", "item", "request":
				visit(v)
			case "image_url":
				if v.IsObject() {
					v = v.Get("url")
				}
				dataURL(v)
			case "source":
				if node.Get("type").Str == "image" {
					if v.Get("type").Str == "base64" {
						inline(v.Get("data"), v.Get("media_type"))
					} else if v.Get("type").Str == "url" {
						if encoded, format := smaller(v.Get("url").Str, ""); encoded != "" {
							edits = append(edits, edit{v, `{"type":"base64","media_type":"` + format + `","data":"` + encoded + `"}`})
						}
					}
				}
			case "inlineData", "inline_data":
				mime := v.Get("mimeType")
				if !mime.Exists() {
					mime = v.Get("mime_type")
				}
				inline(v.Get("data"), mime)
			case "fileData", "file_data":
				mediaKey, uriKey, keyName := "mimeType", "fileUri", "inlineData"
				if key.Str == "file_data" {
					mediaKey, uriKey, keyName = "mime_type", "file_uri", "inline_data"
				}
				if strings.HasPrefix(v.Get(mediaKey).Str, "image/") {
					if enc, format := smaller(v.Get(uriKey).Str, ""); enc != "" {
						edits = append(edits, edit{key, strconv.Quote(keyName)}, edit{v, `{"` + mediaKey + `":"` + format + `","data":"` + enc + `"}`})
					}
				}
			case "image", "images", "markup", "reference_images":
				imageItem := func(item gjson.Result) {
					if item.IsObject() && item.Get("url").Exists() {
						dataURL(item.Get("url"))
					} else if item.IsObject() {
						visit(item)
					} else {
						dataURL(item)
					}
				}
				if v.IsArray() {
					v.ForEach(func(_, item gjson.Result) bool {
						imageItem(item)
						return true
					})
				} else {
					imageItem(v)
				}
			}
			return true
		})
	}
	visit(gjson.ParseBytes(body))
	if len(edits) == 0 {
		return body
	}
	sort.Slice(edits, func(i, j int) bool { return edits[i].field.Index < edits[j].field.Index })
	var out []byte
	last := 0
	for _, e := range edits {
		out = append(out, body[last:e.field.Index]...)
		out = append(out, e.value...)
		last = e.field.Index + len(e.field.Raw)
	}
	return append(out, body[last:]...)
}
