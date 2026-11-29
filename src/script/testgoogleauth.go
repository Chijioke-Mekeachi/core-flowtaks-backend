package script

import (
	"fmt"
	"os"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

func TestGoogleOAuth() (string, error) {
	config := &oauth2.Config{
		ClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		RedirectURL:  os.Getenv("GOOGLE_REDIRECT_URL"),
		Scopes: []string{
			"openid",
			"email",
			"profile",
		},
		Endpoint: google.Endpoint,
	}

	if config.ClientID == "" || config.ClientSecret == "" || config.RedirectURL == "" {
		return "", fmt.Errorf("google OAuth environment variables are missing")
	}

	authURL := config.AuthCodeURL("test-state", oauth2.AccessTypeOffline)

	return authURL, nil
}