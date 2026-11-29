
package downloader

import (
    "net/http"
    "strings"
)

type RequestInfo struct {
    URL           string
    Cookie        string
    Authorization string
    Referrer      string
    UserAgent     string
    Headers       map[string]string
}

func (info RequestInfo) applyHeaders(request *http.Request) {
    if info.Cookie != "" {
        request.Header.Set("Cookie", info.Cookie)
    }

    if info.Referrer != "" {
        request.Header.Set("Referer", info.Referrer)
    }

    if info.UserAgent != "" {
        request.Header.Set("User-Agent", info.UserAgent)
    }

    if info.Authorization != "" {
        request.Header.Set("Authorization", info.Authorization)
    }

    for name, value := range info.Headers {
        name = http.CanonicalHeaderKey(name)

        switch strings.ToLower(name) { 
            case "cookie", "authorization", "referer", "user-agent","host", "content-length", "connection", "accept-encoding":
                continue
        }

        request.Header.Set(name, value)
    }
}

func (info *RequestInfo) separateSensitiveHeaders() {
	headers := make(map[string]string, len(info.Headers))

	for name, value := range info.Headers {
		name = http.CanonicalHeaderKey(name)

		switch strings.ToLower(name) {
            case "authorization":
                if info.Authorization == "" {
                    info.Authorization = value
                }

            case "cookie":
                if info.Cookie == "" {
                    info.Cookie = value
                }

            case "referer":
                if info.Referrer == "" {
                    info.Referrer = value
                }

            case "user-agent":
                if info.UserAgent == "" {
                    info.UserAgent = value
                }

            case "host", "content-length", "connection", "accept-encoding", "transfer-encoding", "proxy-authorization", "upgrade", "trailer":
                continue

            default:
                headers[name] = value
            }
	}

	info.Headers = headers
}