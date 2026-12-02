package downloads

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
)

// An ETag is scoped to one resource, including the final URL after redirects.
// Keep it with the current task only. After restart, a partial without a checksum
// is downloaded again because its provenance can no longer be verified.
type representation struct {
	url  string
	etag string
}

func responseRepresentation(resp *http.Response) representation {
	etag := strings.TrimSpace(resp.Header.Get("ETag"))
	if len(etag) < 2 || etag[0] != '"' || etag[len(etag)-1] != '"' || strings.ContainsRune(etag[1:len(etag)-1], '"') || resp.Request == nil {
		return representation{}
	}
	return representation{url: resp.Request.URL.String(), etag: etag}
}

func (te *taskEntry) discardPartial() error {
	te.partial = representation{}
	if te.rec.TempPath == "" {
		return nil
	}
	if err := os.Remove(te.rec.TempPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("не удалось очистить временный файл: %w", err)
	}
	return nil
}

// Validate a response to our open-ended range request before appending bytes.
func resumedSize(resp *http.Response, offset, expectedSize int64, previous representation) (int64, bool) {
	if previous.etag != "" && responseRepresentation(resp) != previous {
		return 0, false
	}
	interval, ok := strings.CutPrefix(strings.TrimSpace(resp.Header.Get("Content-Range")), "bytes ")
	if !ok || offset <= 0 {
		return 0, false
	}
	start, interval, ok := strings.Cut(interval, "-")
	end, total, split := strings.Cut(interval, "/")
	if !ok || !split {
		return 0, false
	}
	first, err1 := strconv.ParseUint(start, 10, 63)
	last, err2 := strconv.ParseUint(end, 10, 63)
	length, err3 := strconv.ParseUint(total, 10, 63)
	if err1 != nil || err2 != nil || err3 != nil || first != uint64(offset) || length <= first || last != length-1 {
		return 0, false
	}
	if (expectedSize > 0 && int64(length) != expectedSize) || (resp.ContentLength >= 0 && resp.ContentLength != int64(length-first)) {
		return 0, false
	}
	return int64(length), true
}
