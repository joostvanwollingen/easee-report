package auth

import (
	"fmt"

	"github.com/zalando/go-keyring"
)

const serviceName = "easee-report"

// StoreCredentials saves the username and password in the system keychain.
func StoreCredentials(username, password string) error {
	if err := keyring.Set(serviceName, "username", username); err != nil {
		return fmt.Errorf("storing username: %w", err)
	}
	if err := keyring.Set(serviceName, "password", password); err != nil {
		return fmt.Errorf("storing password: %w", err)
	}
	return nil
}

// LoadCredentials retrieves the username and password from the system keychain.
// Returns ("", "", nil) if no credentials are stored.
func LoadCredentials() (username, password string, err error) {
	username, err = keyring.Get(serviceName, "username")
	if err == keyring.ErrNotFound {
		return "", "", nil
	}
	if err != nil {
		return "", "", fmt.Errorf("reading username: %w", err)
	}

	password, err = keyring.Get(serviceName, "password")
	if err == keyring.ErrNotFound {
		return "", "", nil
	}
	if err != nil {
		return "", "", fmt.Errorf("reading password: %w", err)
	}

	return username, password, nil
}

// HasCredentials returns true if credentials are stored in the keychain.
func HasCredentials() (bool, error) {
	u, p, err := LoadCredentials()
	if err != nil {
		return false, err
	}
	return u != "" && p != "", nil
}

// DeleteCredentials removes stored credentials from the keychain.
func DeleteCredentials() error {
	_ = keyring.Delete(serviceName, "username")
	_ = keyring.Delete(serviceName, "password")
	return nil
}
