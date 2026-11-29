
package bridge

type DownloadRequest struct {
    Type      string            `json:"type"`
    URL       string            `json:"url"`
    Cookie    string            `json:"cookie"`
    Referrer  string            `json:"referrer"`
    UserAgent string            `json:"userAgent"`
    Headers  map[string]string `json:"headers"`
}

type Response struct {
    Accepted   bool   `json:"accepted"`
    DownloadID int64  `json:"download_id,omitempty"`
    Error      string `json:"error,omitempty"`
}
