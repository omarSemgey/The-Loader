package downloader

import (
	"context"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/omarSemgey/The-Loader/logging"
)

type downloadMetadata struct {
	name                string
	size                int64 // -1 means unknown
	rangeSupported      bool
	etag                string
	lastModified        string
	initialResponseTime time.Duration
	checksum            string
}

func (d *Downloader) getDownloadMetadata(ctx context.Context, info RequestInfo) (downloadMetadata, error) {
	var metadata downloadMetadata

	err := d.retry(ctx, d.config.MetadataRetry, "fetching file details for "+logging.SafeURL(info.URL), -1, func() error {
		var err error
		metadata, err = d.getDownloadMetadataAttempt(ctx, info)
		return err
	})

	if err != nil {
		return downloadMetadata{size: -1, rangeSupported: false}, fmt.Errorf("fetching metadata: %w", err)

	}

	return metadata, nil
}

func (d *Downloader) getDownloadMetadataAttempt(ctx context.Context, info RequestInfo) (downloadMetadata, error) {
	metadata := downloadMetadata{
		size:           -1,
		rangeSupported: false,
	}

	parsedURL, err := url.Parse(info.URL)

	if err != nil {
		return metadata, err
	}

	metadata.name = path.Base(parsedURL.Path)

	if metadata.name == "." || metadata.name == "/" {
		metadata.name = fmt.Sprintf("download_%d", time.Now().UnixNano())
	}

	headRequest, err := http.NewRequestWithContext(ctx, http.MethodHead, info.URL, nil)

	if err != nil {
		return metadata, err
	}

	info.applyHeaders(headRequest)
	headRequest.Header.Set("Want-Repr-Digest", "sha-256=10")

	headersResponse, err := d.client.Do(headRequest)

	if err != nil {
		return metadata, err
	}

	status := headersResponse.StatusCode

	if status >= 200 && status < 300 {
		metadata.checksum = parseSHA256ReprDigest(headersResponse.Header.Values("Repr-Digest"))

		disposition := headersResponse.Header.Get("Content-Disposition")

		if disposition != "" {
			_, params, parseErr := mime.ParseMediaType(disposition)
			if parseErr == nil && params["filename"] != "" {
				metadata.name = path.Base(params["filename"])
			}
		}

		size, parseErr := strconv.ParseInt(headersResponse.Header.Get("Content-Length"), 10, 64)

		if parseErr == nil && size >= 0 {
			metadata.size = size
		}

		metadata.etag = headersResponse.Header.Get("ETag")
		metadata.lastModified = headersResponse.Header.Get("Last-Modified")

	} else if status != http.StatusMethodNotAllowed && status != http.StatusNotImplemented {

		headersResponse.Body.Close()

		return metadata, &StatusError{Code: status}
	}

	headersResponse.Body.Close()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, info.URL, nil)

	if err != nil {
		return metadata, err
	}

	info.applyHeaders(request)
	request.Header.Set("Range", "bytes=0-0")
	request.Header.Set("Want-Repr-Digest", "sha-256=10")

	start := time.Now()

	resp, err := d.client.Do(request)

	if err != nil {
		return metadata, err
	}

	metadata.initialResponseTime = time.Since(start)

	switch resp.StatusCode {
	case http.StatusPartialContent:
		contentRange := resp.Header.Get("Content-Range")
		total, validTotal := parseContentRangeTotal(contentRange)
		validRange := verifyContentRange(contentRange)

		if validRange && validTotal {
			if metadata.size >= 0 && metadata.size != total {
				metadata.rangeSupported = false
			} else {
				metadata.rangeSupported = true
				metadata.size = total
			}
		} else {
			metadata.rangeSupported = false
		}

		metadata.rangeSupported = true

	case http.StatusOK:
		metadata.rangeSupported = false

		if metadata.size < 0 {
			size, parseErr := strconv.ParseInt(resp.Header.Get("Content-Length"), 10, 64)
			if parseErr == nil && size >= 0 {
				metadata.size = size
			}
		}

	default:
		status := resp.StatusCode
		resp.Body.Close()
		return metadata, &StatusError{Code: status}
	}

	if metadata.checksum == "" {
		metadata.checksum = parseSHA256ReprDigest(resp.Header.Values("Repr-Digest"))
	}

	resp.Body.Close()

	return metadata, nil
}

func parseContentRangeTotal(value string) (int64, bool) {
	_, total, ok := strings.Cut(value, "/")

	if !ok || total == "*" {
		return -1, false
	}

	size, err := strconv.ParseInt(total, 10, 64)

	if err != nil || size < 0 {
		return -1, false
	}

	return size, true
}

func verifyContentRange(value string) bool {
    byteRange, _, ok := strings.Cut(strings.TrimSpace(value), "/")
    if !ok {
        return false
    }

    byteRange = strings.TrimPrefix(byteRange, "bytes ")

    start, end, ok := strings.Cut(byteRange, "-")
    if !ok {
        return false
    }

    return start == "0" && end == "0"
}