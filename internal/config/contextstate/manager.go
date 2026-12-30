package contextstate

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/mitchellh/go-homedir"

	"github.com/thalassa-cloud/cli/internal/credentials"
	"github.com/thalassa-cloud/cli/internal/dirconfig"
	"github.com/thalassa-cloud/cli/internal/projectresolve"
)

const (
	DefaultConfigFilename = ".tcloud"
	DefaultAPIURL         = "https://api.thalassa.cloud"
)

const (
	ThalassaConfigEnvVar  = "THALASSA_CONFIG"
	ThalassaCConfigEnvVar = "THALASSACONFIG"

	ThalassaAccessTokenEnvVar         = "THALASSA_ACCESS_TOKEN"
	ThalassaPersonalAccessTokenEnvVar = "THALASSA_PERSONAL_ACCESS_TOKEN"
	ThalassaOIDCClientIDEnvVar        = "THALASSA_CLIENT_ID"
	ThalassaOIDCClientSecretEnvVar    = "THALASSA_CLIENT_SECRET"
	ThalassaOrganisationIDEnvVar      = "THALASSA_ORGANISATION_ID"
	ThalassaProjectIDEnvVar           = "THALASSA_PROJECT_ID"

	ThalassaAPIEndpointEnvVar     = "THALASSA_API_ENDPOINT"
	ThalassaCredentialStoreEnvVar = credentials.ThalassaCredentialStoreEnvVar
)

var (
	globalConfigManager     ConfigManager
	OrganisationFlag        string
	ProjectFlag             string
	EndpointFlag            string
	PersonalAccessTokenFlag string

	AccessTokenFlag string

	OidcClientIDFlag     string
	OidcClientSecretFlag string

	BrowserLoginFlag bool

	DebugFlag   bool
	ContextFlag string
)

// ConfigManager defines an interface for managing contexts within the application.
// It provides methods to get, set, and manipulate contexts, as well as to load and save configurations.
type ConfigManager interface {
	// Get returns the current context from the config file (current-context).
	// It returns an error if there is an issue retrieving the context.
	Get() (Context, error)

	// GetByName returns the named context from the config file without changing current-context.
	GetByName(name string) (Context, error)

	// Set sets the current context to the one specified by name.
	// It returns an error if there is an issue setting the context.
	Set(name string) error

	// AddOrMergeContext adds a new context or merges it with an existing one.
	// It returns an error if there is an issue adding or merging the context.
	AddOrMergeContext(context Context) error

	// Load loads the context configuration from a persistent storage.
	// It returns an error if there is an issue loading the configuration.
	Load() error

	// Save saves the current context configuration to a persistent storage.
	// It returns an error if there is an issue saving the configuration.
	Save() error

	// RemoveContext removes a context from the configuration.
	// It returns an error if there is an issue removing the context.
	RemoveContext(name string) error

	// RemoveContextUser removes a user from the configuration.
	// It returns an error if there is an issue removing the user.
	RemoveContextUser(name string) error

	// RemoveContextServer removes a server from the configuration.
	// It returns an error if there is an issue removing the server.
	RemoveContextServer(name string) error

	// Config returns the current configuration.
	Config() Config

	// SanitizedConfig returns the current configuration with secrets redacted.
	SanitizedConfig() Config

	// FixPermissions restricts the config file to owner-only access.
	FixPermissions() error

	// MigrateCredentialsToKeychain moves plaintext credentials from the config file into the keychain.
	MigrateCredentialsToKeychain() error
}

func Init() {
	configFilename := getConfigFilename()
	globalConfigManager = NewConfigFileContextManager(configFilename)
	if err := globalConfigManager.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		fmt.Printf("Failed to initialize context: %v\n", err)
		os.Exit(1)
	}
	if err := dirconfig.Load(); err != nil {
		fmt.Printf("Failed to load directory config: %v\n", err)
		os.Exit(1)
	}
}

func getConfigFilename() string {
	if configFilename := os.Getenv(ThalassaConfigEnvVar); configFilename != "" {
		return configFilename
	}
	if configFilename := os.Getenv(ThalassaCConfigEnvVar); configFilename != "" {
		return configFilename
	}
	home, err := homedir.Dir()
	if err != nil {
		fmt.Printf("Failed to get home directory: %v\n", err)
		os.Exit(1)
	}
	return fmt.Sprintf("%s/%s", home, DefaultConfigFilename)
}

func GlobalConfigManager() ConfigManager {
	return globalConfigManager
}

func ConfigFilename() string {
	return getConfigFilename()
}

func FixConfigPermissions() error {
	filename := getConfigFilename()
	if _, err := os.Stat(filename); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("config file not found: %s", filename)
		}
		return err
	}
	return globalConfigManager.FixPermissions()
}

func MigrateCredentialsToKeychain() error {
	return globalConfigManager.MigrateCredentialsToKeychain()
}

func GetContextConfiguration() (Context, error) {
	return getEffectiveContext()
}

func Set(name string) error {
	return globalConfigManager.Set(name)
}

func CombineConfigContext(context Context) error {
	return globalConfigManager.AddOrMergeContext(context)
}

func Load() error {
	return globalConfigManager.Load()
}

func Save() error {
	return globalConfigManager.Save()
}

func Name() string {
	return effectiveContextName()
}

func Organisation() string {
	if OrganisationFlag != "" {
		return OrganisationFlag
	}
	if organisation := os.Getenv(ThalassaOrganisationIDEnvVar); organisation != "" {
		return organisation
	}
	if organisation := dirconfig.Current().Config.Organisation; organisation != "" {
		return organisation
	}

	currentcontext, err := getEffectiveContext()
	if err != nil {
		return ""
	}
	return currentcontext.Organisation
}

func Project() string {
	if ProjectFlag != "" {
		return projectresolve.NormalizeProjectRef(ProjectFlag)
	}
	if project := os.Getenv(ThalassaProjectIDEnvVar); project != "" {
		return projectresolve.NormalizeProjectRef(project)
	}
	if project := dirconfig.Current().Config.Project; project != "" {
		return projectresolve.NormalizeProjectRef(project)
	}

	currentcontext, err := getEffectiveContext()
	if err != nil {
		return ""
	}
	return currentcontext.Project
}

func Server() string {
	if EndpointFlag != "" {
		return EndpointFlag
	}
	if server := os.Getenv(ThalassaAPIEndpointEnvVar); server != "" {
		return server
	}

	currentcontext, err := getEffectiveContext()
	if err != nil {
		return DefaultAPIURL
	}
	if currentcontext.Servers.API.Server != "" {
		return currentcontext.Servers.API.Server
	}
	return DefaultAPIURL
}

func AccessToken() string {
	if token := ExplicitAccessToken(); token != "" {
		return token
	}
	return StoredAccessToken()
}

// ExplicitAccessToken returns --access-token or THALASSA_ACCESS_TOKEN.
// A stored context access token is not an explicit override.
func ExplicitAccessToken() string {
	if AccessTokenFlag != "" {
		return AccessTokenFlag
	}
	return os.Getenv(ThalassaAccessTokenEnvVar)
}

// StoredAccessToken returns the browser access token from the active context.
func StoredAccessToken() string {
	currentcontext, err := getEffectiveContext()
	if err != nil {
		return ""
	}
	return currentcontext.Users.User.AccessToken
}

func PersonalAccessToken() string {
	if token := ExplicitPersonalAccessToken(); token != "" {
		return token
	}
	return StoredPersonalAccessToken()
}

// ExplicitPersonalAccessToken returns --token or THALASSA_PERSONAL_ACCESS_TOKEN.
// A stored context PAT is not an explicit override.
func ExplicitPersonalAccessToken() string {
	if PersonalAccessTokenFlag != "" {
		return PersonalAccessTokenFlag
	}
	return os.Getenv(ThalassaPersonalAccessTokenEnvVar)
}

// StoredPersonalAccessToken returns the PAT from the active context.
func StoredPersonalAccessToken() string {
	currentcontext, err := getEffectiveContext()
	if err != nil {
		return ""
	}
	return currentcontext.Users.User.Token
}

// Realm returns the OIDC realm URL stored on the active context server.
func Realm() string {
	currentcontext, err := getEffectiveContext()
	if err != nil {
		return ""
	}
	return currentcontext.Servers.API.Realm
}

func ClientIdOrFlag() string {
	if OidcClientIDFlag != "" {
		return OidcClientIDFlag
	}
	if clientID := os.Getenv(ThalassaOIDCClientIDEnvVar); clientID != "" {
		return clientID
	}
	return ClientId()
}

func ClientId() string {
	currentcontext, err := getEffectiveContext()
	if err != nil {
		return ""
	}
	return currentcontext.Users.User.ClientID
}

func ClientSecretOrFlag() string {
	if OidcClientSecretFlag != "" {
		return OidcClientSecretFlag
	}
	if clientSecret := os.Getenv(ThalassaOIDCClientSecretEnvVar); clientSecret != "" {
		return clientSecret
	}
	return ClientSecret()
}

func ClientSecret() string {
	currentcontext, err := getEffectiveContext()
	if err != nil {
		return ""
	}
	return currentcontext.Users.User.ClientSecret
}

func GetContext() (Context, error) {
	return getEffectiveContext()
}

func effectiveContextName() string {
	if ContextFlag != "" {
		return ContextFlag
	}
	if name := dirconfig.Current().Config.Context; name != "" {
		return name
	}
	if globalConfigManager == nil {
		return ""
	}
	return globalConfigManager.Config().CurrentContext
}

func getEffectiveContext() (Context, error) {
	if globalConfigManager == nil {
		return Context{}, errors.New("no current context set in config")
	}
	return globalConfigManager.GetByName(effectiveContextName())
}

func Debug() bool {
	return DebugFlag
}
