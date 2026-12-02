package databases

import (
	"fmt"
	"strings"

	"github.com/thalassa-cloud/client-go/dbaas"
)

func parseExtensions(values []string) (*dbaas.PgDatabaseExtensions, error) {
	if len(values) == 0 {
		return nil, nil
	}

	extensions := make([]dbaas.DatabasePostgresExtension, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			return nil, fmt.Errorf("extension name must not be empty")
		}

		name, version, found := strings.Cut(value, ":")
		name = strings.TrimSpace(name)
		if name == "" {
			return nil, fmt.Errorf("extension name must not be empty")
		}

		ext := dbaas.DatabasePostgresExtension{Name: name}
		if found {
			version = strings.TrimSpace(version)
			if version == "" {
				return nil, fmt.Errorf("extension version must not be empty for %s", name)
			}
			ext.Version = version
		}
		extensions = append(extensions, ext)
	}

	return &dbaas.PgDatabaseExtensions{Extensions: extensions}, nil
}

func parseAutoUpdateExtensions(value string) (dbaas.DbClusterPostgresDatabaseAutoUpdateExtensions, error) {
	switch dbaas.DbClusterPostgresDatabaseAutoUpdateExtensions(value) {
	case dbaas.DbClusterPostgresDatabaseAutoUpdateExtensionsNone,
		dbaas.DbClusterPostgresDatabaseAutoUpdateExtensionsCustomerManaged,
		dbaas.DbClusterPostgresDatabaseAutoUpdateExtensionsAll:
		return dbaas.DbClusterPostgresDatabaseAutoUpdateExtensions(value), nil
	default:
		return "", fmt.Errorf("auto-update-extensions must be one of: none, customerManaged, all")
	}
}

func formatExtensionList(extensions *dbaas.PgDatabaseExtensions) string {
	if extensions == nil || len(extensions.Extensions) == 0 {
		return "-"
	}
	parts := make([]string, 0, len(extensions.Extensions))
	for _, ext := range extensions.Extensions {
		if ext.Version != "" {
			parts = append(parts, fmt.Sprintf("%s:%s", ext.Name, ext.Version))
		} else {
			parts = append(parts, ext.Name)
		}
	}
	return strings.Join(parts, ",")
}
