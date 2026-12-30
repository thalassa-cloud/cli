package thalassaclient

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zalando/go-keyring"

	"github.com/thalassa-cloud/cli/internal/config/contextstate"
	"github.com/thalassa-cloud/cli/internal/credentials"
	"github.com/thalassa-cloud/cli/internal/dirconfig"
)

func TestSelectAuth(t *testing.T) {
	tests := []struct {
		name         string
		storedAccess string
		storedPAT    string
		accessFlag   string
		patFlag      string
		patEnv       string
		wantMethod   authMethod
		wantAccess   string
		wantPAT      string
	}{
		{
			name:         "explicit --token wins over a stored browser access token",
			storedAccess: "stored-access",
			storedPAT:    "stored-pat",
			patFlag:      "flag-pat",
			wantMethod:   authPersonalAccessToken,
			wantPAT:      "flag-pat",
		},
		{
			name:         "THALASSA_PERSONAL_ACCESS_TOKEN wins over a stored browser access token",
			storedAccess: "stored-access",
			storedPAT:    "stored-pat",
			patEnv:       "env-pat",
			wantMethod:   authPersonalAccessToken,
			wantPAT:      "env-pat",
		},
		{
			name:         "explicit --access-token still wins over --token",
			storedAccess: "stored-access",
			accessFlag:   "flag-access",
			patFlag:      "flag-pat",
			wantMethod:   authAccessToken,
			wantAccess:   "flag-access",
		},
		{
			name:         "stored browser access token still wins over a stored PAT when no flag or env override is set",
			storedAccess: "stored-access",
			storedPAT:    "stored-pat",
			wantMethod:   authAccessToken,
			wantAccess:   "stored-access",
		},
		{
			name:       "stored PAT is used when no access token is present",
			storedPAT:  "stored-pat",
			wantMethod: authPersonalAccessToken,
			wantPAT:    "stored-pat",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupAuthTestContext(t, tt.storedAccess, tt.storedPAT)

			contextstate.AccessTokenFlag = tt.accessFlag
			contextstate.PersonalAccessTokenFlag = tt.patFlag
			t.Setenv(contextstate.ThalassaPersonalAccessTokenEnvVar, tt.patEnv)
			t.Setenv(contextstate.ThalassaAccessTokenEnvVar, "")

			got, err := selectAuth()
			require.NoError(t, err)
			assert.Equal(t, tt.wantMethod, got.method)
			assert.Equal(t, tt.wantAccess, got.accessToken)
			assert.Equal(t, tt.wantPAT, got.personalAccessToken)
		})
	}
}

func setupAuthTestContext(t *testing.T, storedAccess, storedPAT string) {
	t.Helper()
	keyring.MockInit()
	t.Cleanup(credentials.ResetKeyring)
	t.Cleanup(func() {
		contextstate.AccessTokenFlag = ""
		contextstate.PersonalAccessTokenFlag = ""
		contextstate.OidcClientIDFlag = ""
		contextstate.OidcClientSecretFlag = ""
		dirconfig.Reset()
	})

	t.Setenv(credentials.ThalassaCredentialStoreEnvVar, credentials.StoreFile)
	t.Setenv(dirconfig.EnvDisable, "0")
	t.Setenv(contextstate.ThalassaOIDCClientIDEnvVar, "")
	t.Setenv(contextstate.ThalassaOIDCClientSecretEnvVar, "")

	path := filepath.Join(t.TempDir(), ".tcloud")
	config := `configVersion: v1
current-context: default
contexts:
  - name: default
    context:
      api: api.example.com
      user: default
servers:
  - name: api.example.com
    api:
      server: https://api.example.com
users:
  - name: default
    credentialStore: file
    user:
      token: ` + storedPAT + `
      accessToken: ` + storedAccess + `
`
	require.NoError(t, os.WriteFile(path, []byte(config), 0o600))
	t.Setenv(contextstate.ThalassaConfigEnvVar, path)
	dirconfig.Reset()
	contextstate.Init()
}
