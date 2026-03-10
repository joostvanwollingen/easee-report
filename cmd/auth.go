package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"syscall"

	"easee-report/internal/api"
	"easee-report/internal/auth"

	"golang.org/x/term"
)

// AuthLogin prompts the user for credentials and stores them in the keychain.
func AuthLogin() error {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Easee username (email): ")
	username, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("reading username: %w", err)
	}
	username = strings.TrimSpace(username)

	fmt.Print("Easee password: ")
	passwordBytes, err := term.ReadPassword(int(syscall.Stdin))
	if err != nil {
		return fmt.Errorf("reading password: %w", err)
	}
	fmt.Println() // newline after hidden input
	password := string(passwordBytes)

	if err := auth.StoreCredentials(username, password); err != nil {
		return fmt.Errorf("storing credentials: %w", err)
	}

	fmt.Println("Credentials stored successfully.")
	return nil
}

// AuthStatus checks if credentials are stored and optionally validates them.
func AuthStatus() error {
	has, err := auth.HasCredentials()
	if err != nil {
		return fmt.Errorf("checking credentials: %w", err)
	}

	if !has {
		fmt.Println("Status: No credentials stored.")
		fmt.Println("Run 'easee-report auth login' to store your credentials.")
		return nil
	}

	fmt.Println("Credentials: stored")

	// Verify by getting a token
	username, password, err := auth.LoadCredentials()
	if err != nil {
		return fmt.Errorf("loading credentials: %w", err)
	}

	client := api.NewClient()
	if err := client.Login(username, password); err != nil {
		fmt.Println("Token:       INVALID (login failed)")
		fmt.Printf("Error:       %v\n", err)
		return nil
	}

	fmt.Println("Token:       valid")
	return nil
}

// EnsureCredentials makes sure credentials exist, prompting if they don't.
func EnsureCredentials() (string, string, error) {
	has, err := auth.HasCredentials()
	if err != nil {
		return "", "", err
	}

	if !has {
		fmt.Println("No credentials found. Please log in first.")
		fmt.Println()
		if err := AuthLogin(); err != nil {
			return "", "", err
		}
	}

	username, password, err := auth.LoadCredentials()
	if err != nil {
		return "", "", fmt.Errorf("loading credentials: %w", err)
	}

	return username, password, nil
}
