package httpengine

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"os"

	"github.com/dunglas/httpsfv"
	"github.com/omarSemgey/The-Loader/internal/database"
)

func (d *Engine) verifyDownloadChecksum(download database.Download) error {
	if download.Checksum == "" {
		return nil
	}

	file, err := os.Open(download.FilePath)
	if err != nil {
		return fmt.Errorf("open file for integrity verification: %w", err)
	}
	defer file.Close()

	hash := sha256.New()

	_, err = io.Copy(hash, file)

	if err != nil {
		return fmt.Errorf("calculate file checksum: %w", err)
	}

	actualChecksum := base64.StdEncoding.EncodeToString(hash.Sum(nil))

	if actualChecksum != download.Checksum {
		return fmt.Errorf("download integrity verification failed: expected SHA-256 %s, got %s", download.Checksum, actualChecksum)
	}

	return nil
}

func parseSHA256ReprDigest(headerValues []string) string {
	if len(headerValues) == 0 {
		return ""
	}

	dictionary, err := httpsfv.UnmarshalDictionary(headerValues)

	if err != nil {
		return ""
	}

	member, exists := dictionary.Get("sha-256")

	if !exists {
		return ""
	}

	item, ok := member.(httpsfv.Item)

	if !ok {
		return ""
	}

	digest, ok := item.Value.([]byte)

	if !ok || len(digest) != sha256.Size {
		return ""
	}

	return base64.StdEncoding.EncodeToString(digest)
}
