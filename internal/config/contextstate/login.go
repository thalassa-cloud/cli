package contextstate

import (
	"context"
	"fmt"
	"net/url"
	"time"
)

func Login(ctx context.Context, token string) error {
	context, err := GetContextConfiguration()
	if err != nil {
		return err
	}
	storePersonalAccessToken(&context.Users.User, token)
	ApplyPreferredCredentialStoreForNewLogin(&context.Users)
	if err := CombineConfigContext(context); err != nil {
		return err
	}
	return Save()
}

func LoginWithAPIEndpointOidc(ctx context.Context, clientID, clientSecret, apiEndpoint string) error {
	context, err := GetContextConfiguration()
	if err != nil {
		return err
	}
	// validate api endpoint
	u, err := url.Parse(apiEndpoint)
	if err != nil {
		return fmt.Errorf("invalid api endpoint: %w", err)
	}

	context.Users.User.SetBrowserTokens("", "", time.Time{})
	context.Users.User.ClientID = clientID
	context.Users.User.ClientSecret = clientSecret

	context.Servers.API.Server = u.String()
	ApplyPreferredCredentialStoreForNewLogin(&context.Users)
	if err := CombineConfigContext(context); err != nil {
		return err
	}
	return Save()
}

func LoginWithAccessToken(ctx context.Context, accessToken, apiEndpoint string) error {
	context, err := GetContextConfiguration()
	if err != nil {
		return err
	}
	// validate api endpoint
	u, err := url.Parse(apiEndpoint)
	if err != nil {
		return fmt.Errorf("invalid api endpoint: %w", err)
	}

	context.Users.User.SetBrowserTokens(accessToken, "", time.Time{})
	context.Servers.API.Server = u.String()
	ApplyPreferredCredentialStoreForNewLogin(&context.Users)
	if err := CombineConfigContext(context); err != nil {
		return err
	}
	return Save()
}

func LoginWithAPIEndpoint(ctx context.Context, token, apiEndpoint string) error {
	context, err := GetContextConfiguration()
	if err != nil {
		return err
	}
	// validate api endpoint
	u, err := url.Parse(apiEndpoint)
	if err != nil {
		return fmt.Errorf("invalid api endpoint: %w", err)
	}

	storePersonalAccessToken(&context.Users.User, token)

	context.Servers.API.Server = u.String()
	ApplyPreferredCredentialStoreForNewLogin(&context.Users)
	if err := CombineConfigContext(context); err != nil {
		return err
	}
	return Save()
}

// storePersonalAccessToken saves a PAT and clears any browser or OIDC session.
func storePersonalAccessToken(user *User, token string) {
	user.SetBrowserTokens("", "", time.Time{})
	user.Token = token
}

func Clear() error {
	context, err := GetContextConfiguration()
	if err != nil {
		return err
	}
	return globalConfigManager.RemoveContext(context.Name)
}

func Logout() error {
	context, err := GetContextConfiguration()
	if err != nil {
		return err
	}
	context.Users.User.Token = ""
	context.Users.User.AccessToken = ""
	context.Users.User.ClientID = ""
	context.Users.User.ClientSecret = ""
	context.Users.User.SetBrowserTokens("", "", time.Time{})
	if err := CombineConfigContext(context); err != nil {
		return err
	}
	return Save()
}
