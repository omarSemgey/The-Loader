
package downloader

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/zalando/go-keyring"
)

const credentialService = "The-Loader"

type CredentialStore struct{}

type downloadCredentials struct {
	Cookie        string `json:"cookie"`
	Authorization string `json:"authorization"`
}

func (CredentialStore) save(downloadID int64, credentials downloadCredentials) error {
	if credentials.Cookie == "" && credentials.Authorization == "" {
		return nil
	}

	data, err := json.Marshal(credentials)
	if err != nil {
		return fmt.Errorf("encode download credentials: %w", err)
	}

	err = keyring.Set(credentialService, strconv.FormatInt(downloadID, 10), string(data))
	if err != nil {
		return fmt.Errorf("save download credentials: %w", err)
	}

	return nil
}

func (CredentialStore) Get(downloadID int64) (downloadCredentials, error) {
	value, err := keyring.Get(credentialService, strconv.FormatInt(downloadID, 10))

	if errors.Is(err, keyring.ErrNotFound) {
		return downloadCredentials{}, nil
	}

	if err != nil {
		return downloadCredentials{}, fmt.Errorf("retrieve download credentials: %w", err)
	}

	var credentials downloadCredentials

	err = json.Unmarshal([]byte(value), &credentials)
	if err != nil {
		return downloadCredentials{}, fmt.Errorf("decode download credentials: %w", err)
	}

	return credentials, nil
}

func (CredentialStore) Delete(downloadID int64) error {
	err := keyring.Delete(credentialService, strconv.FormatInt(downloadID, 10))

	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("delete download credentials: %w", err)
	}

	return nil
}
