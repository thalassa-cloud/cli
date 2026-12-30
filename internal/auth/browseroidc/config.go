package browseroidc

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
)

const (
	DefaultRealmURL         = "https://login.thalassa.cloud/realms/thalassa-cloud"
	ProductionAPIURL        = "https://api.thalassa.cloud"
	ClientID                = "tcloud"
	ThalassaOIDCRealmEnvVar = "THALASSA_OIDC_REALM"

	defaultCallbackHost = "127.0.0.1"
	callbackPath        = "/auth/callback"
)

// CallbackPorts are tried in order when starting the browser login callback listener.
// Register each redirect URI in the OIDC client configuration.
var CallbackPorts = []string{"8765", "8766", "8767", "8768", "8769", "8770"}

// ResolveRealmURL selects the OIDC realm for browser login and token refresh.
// Priority: THALASSA_OIDC_REALM, context realm, then the production default
// only when the API endpoint is the production API.
func ResolveRealmURL(apiEndpoint, contextRealm string) (string, error) {
	if realm := strings.TrimSpace(os.Getenv(ThalassaOIDCRealmEnvVar)); realm != "" {
		return normalizeAndValidateRealmURL(realm)
	}
	if realm := strings.TrimSpace(contextRealm); realm != "" {
		return normalizeAndValidateRealmURL(realm)
	}
	if isProductionAPI(apiEndpoint) {
		return DefaultRealmURL, nil
	}
	return "", fmt.Errorf("OIDC realm is not configured for API %s; set THALASSA_OIDC_REALM or the context realm", strings.TrimSpace(apiEndpoint))
}

func normalizeAndValidateRealmURL(realm string) (string, error) {
	realm = strings.TrimRight(strings.TrimSpace(realm), "/")
	if err := validateRealmURL(realm); err != nil {
		return "", err
	}
	return realm, nil
}

func isProductionAPI(apiEndpoint string) bool {
	return strings.TrimRight(strings.TrimSpace(apiEndpoint), "/") == ProductionAPIURL
}

func validateRealmURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("parse realm URL: %w", err)
	}
	if u.Scheme == "https" && u.Host != "" {
		return nil
	}
	if u.Scheme == "http" && isLoopbackHost(u.Hostname()) {
		return nil
	}
	return fmt.Errorf("realm URL must use https")
}

func validateLoopbackRedirectURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("parse redirect url: %w", err)
	}
	if u.Scheme != "http" || !isLoopbackHost(u.Hostname()) {
		return fmt.Errorf("redirect URL must use http://127.0.0.1 or http://localhost")
	}
	return nil
}

func isLoopbackHost(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func authURL(realm string) string {
	return realm + "/protocol/openid-connect/auth"
}

func tokenURL(realm string) string {
	return realm + "/protocol/openid-connect/token"
}

func DefaultRedirectURL() string {
	return RedirectURLForPort(CallbackPorts[0])
}

func RedirectURLForPort(port string) string {
	return "http://" + defaultCallbackHost + ":" + port + callbackPath
}
