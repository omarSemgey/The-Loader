
package downloader

import (
	"crypto/sha256"
	"encoding/base64"
	"os"
	"testing"

	"github.com/omarSemgey/The-Loader/database"
)

func TestVerifyDownloadChecksum(t *testing.T) {
	content := []byte("hello world")
	hash := sha256.Sum256(content)
	checksum := base64.StdEncoding.EncodeToString(hash[:])

	filePath := t.TempDir() + "/test.txt"

	if err := os.WriteFile(filePath, content, 0600); err != nil {
		t.Fatal(err)
	}

	d := &Downloader{}

	tests := []struct {
		name     string
		checksum string
		wantErr  bool
	}{
		{"valid checksum", checksum, false},
		{"invalid checksum", "invalid", true},
		{"missing checksum", "", false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			download := database.Download{
				FilePath: filePath,
				Checksum: test.checksum,
			}

			err := d.verifyDownloadChecksum(download)

			if (err != nil) != test.wantErr {
				t.Errorf("expected error: %v, got: %v", test.wantErr, err)
			}
		})
	}
}

func TestVerifyDownloadChecksumMissingFile(t *testing.T) {
	d := &Downloader{}

	err := d.verifyDownloadChecksum(database.Download{
		FilePath: t.TempDir() + "/missing.txt",
		Checksum: "some-checksum",
	})

	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestParseSHA256ReprDigest(t *testing.T) {
	digest := sha256.Sum256([]byte("hello world"))
	encoded := base64.StdEncoding.EncodeToString(digest[:])

	tests := []struct {
		name    string
		headers []string
		want    string
	}{
		{
			name:    "valid digest",
			headers: []string{"sha-256=:" + encoded + ":"},
			want:    encoded,
		},
		{
			name:    "missing header",
			headers: nil,
			want:    "",
		},
		{
			name:    "missing sha-256",
			headers: []string{"sha-512=:YWJj:"},
			want:    "",
		},
		{
			name:    "invalid header",
			headers: []string{"invalid"},
			want:    "",
		},
		{
			name:    "wrong digest size",
			headers: []string{"sha-256=:YWJj:"},
			want:    "",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := parseSHA256ReprDigest(test.headers)

			if got != test.want {
				t.Errorf("expected %q, got %q", test.want, got)
			}
		})
	}
}
