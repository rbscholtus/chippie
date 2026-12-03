package platform

import (
	"errors"
	"fmt"
)

// Errors from Fetch. A 404 is both ErrHTTPStatus and ErrNotFound.
var (
	ErrHTTPStatus = errors.New("platform: HTTP request failed")
	ErrNotFound   = errors.New("platform: not found")
	ErrTooLarge   = errors.New("platform: response too large")
)

// statusError is the error for an HTTP status other than 200.
func statusError(url string, status int) error {
	if status == http404 {
		return fmt.Errorf("fetch %s: %w: %w (%d)", url, ErrHTTPStatus, ErrNotFound, status)
	}

	return fmt.Errorf("fetch %s: %w: %d", url, ErrHTTPStatus, status)
}

// http404 is http.StatusNotFound, without importing net/http (see Fetch).
const http404 = 404

// Fetch downloads url and returns the body, at most limit bytes. It blocks,
// so call it from a goroutine, never from Update or Draw. In the browser it
// uses fetch() directly, because Go's net/http adds about 1.7 MB (gzip) to
// the WebAssembly binary; native builds use net/http.
//
// func Fetch(ctx context.Context, url string, limit int) ([]byte, error)
// is implemented in fetch_js.go and fetch_other.go, with FetchWithHeaders:
// the same, sending the request headers given.
