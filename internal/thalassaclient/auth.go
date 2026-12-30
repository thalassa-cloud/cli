package thalassaclient

import (
	"errors"

	"github.com/thalassa-cloud/cli/internal/config/contextstate"
)

type authMethod int

const (
	authNone authMethod = iota
	authAccessToken
	authPersonalAccessToken
	authOIDC
)

type authSelection struct {
	method              authMethod
	accessToken         string
	personalAccessToken string
	clientID            string
	clientSecret        string
}

// selectAuth chooses credentials for API calls.
// Explicit flags and env vars win over stored context credentials.
func selectAuth() (authSelection, error) {
	if token := contextstate.ExplicitAccessToken(); token != "" {
		return authSelection{method: authAccessToken, accessToken: token}, nil
	}
	if token := contextstate.ExplicitPersonalAccessToken(); token != "" {
		return authSelection{method: authPersonalAccessToken, personalAccessToken: token}, nil
	}
	if token := contextstate.StoredAccessToken(); token != "" {
		return authSelection{method: authAccessToken, accessToken: token}, nil
	}

	clientID := contextstate.ClientIdOrFlag()
	clientSecret := contextstate.ClientSecretOrFlag()
	if clientID != "" && clientSecret != "" {
		return authSelection{method: authOIDC, clientID: clientID, clientSecret: clientSecret}, nil
	}

	if token := contextstate.StoredPersonalAccessToken(); token != "" {
		return authSelection{method: authPersonalAccessToken, personalAccessToken: token}, nil
	}

	return authSelection{}, errors.New("no authentication method provided")
}

func explicitCredentialOverride() bool {
	return contextstate.ExplicitAccessToken() != "" || contextstate.ExplicitPersonalAccessToken() != ""
}
