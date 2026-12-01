package workloadidentityfederation

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/thalassa-cloud/cli/internal/completion"
	"github.com/thalassa-cloud/cli/internal/config/contextstate"
	"github.com/thalassa-cloud/cli/internal/shared"
	"github.com/thalassa-cloud/cli/internal/thalassaclient"
)

// Persistent flags shared by all bootstrap <platform> subcommands.
var (
	flagRoles            []string
	flagPolicies         []string
	flagTrustedAudiences []string
	flagScopes           []string
	flagProviderName     string
	flagProviderDesc     string
	flagBootstrapName    string
	flagDryRun           bool
	flagNoHints          bool
)

var bootstrapCmd = &cobra.Command{
	Use:   "bootstrap",
	Short: "Provision workload identity for GitHub, GitLab, or Kubernetes",
	Long: fmt.Sprintf(`Creates (when missing) a federated OIDC identity provider, a Thalassa service account,
bindings to organisation role(s) and/or IAM policy(ies), and a federated identity for the workload JWT subject.

Provide at least one --role or --policy (both may be repeated and combined).

Resources are labelled %s=%s and %s=<github|gitlab|kubernetes>.

Subcommands:
  github      — GitHub Actions (issuer %s)
  gitlab      — GitLab CI id_token
  kubernetes  — in-cluster service account JWTs
`,
		LabelManagedBy, ValueManagedBy, LabelWIFVCS, GitHubActionsIssuer),
}

func executeBootstrap(cmd *cobra.Command, opts BootstrapOptions) error {
	opts.RoleRefs = normalizeStringRefs(flagRoles)
	opts.PolicyRefs = normalizeStringRefs(flagPolicies)
	if len(opts.RoleRefs) == 0 && len(opts.PolicyRefs) == 0 {
		return fmt.Errorf("at least one --role or --policy is required")
	}
	opts.ProviderDisplayName = strings.TrimSpace(flagProviderName)
	opts.ProviderDescription = strings.TrimSpace(flagProviderDesc)
	opts.ResourceName = strings.TrimSpace(flagBootstrapName)
	opts.DryRun = flagDryRun

	scopes, err := shared.ParseAccessCredentialScopes(flagScopes)
	if err != nil {
		return err
	}
	opts.AllowedScopes = scopes

	client, err := thalassaclient.GetThalassaClient()
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}

	apiBase := strings.TrimSuffix(strings.TrimSpace(contextstate.Server()), "/")
	if apiBase == "" {
		apiBase = strings.TrimSuffix(contextstate.DefaultAPIURL, "/")
	}
	trusted := append([]string(nil), flagTrustedAudiences...)
	if len(trusted) == 0 {
		trusted = []string{apiBase}
	}
	opts.TrustedAudiences = trusted

	res, err := RunBootstrap(cmd.Context(), client, opts)
	if err != nil {
		return err
	}

	printBootstrapOutcome(opts.VCS, res, flagDryRun)
	if !flagNoHints && !flagDryRun {
		printBootstrapHints(opts, res, apiBase)
	} else if flagDryRun && !flagNoHints {
		fmt.Println("\n(dry-run: hints omitted; run without --dry-run after applying changes)")
	}
	return nil
}

// normalizeStringRefs trims and de-duplicates flag values (case-insensitive on the raw ref).
func normalizeStringRefs(refs []string) []string {
	seen := make(map[string]struct{}, len(refs))
	out := make([]string, 0, len(refs))
	for _, ref := range refs {
		ref = strings.TrimSpace(ref)
		if ref == "" {
			continue
		}
		key := strings.ToLower(ref)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, ref)
	}
	return out
}

// normalizeRoleRefs is kept for tests; prefer normalizeStringRefs.
func normalizeRoleRefs(refs []string) []string {
	return normalizeStringRefs(refs)
}

// parseGitHubRefKind parses --ref-kind for the github bootstrap subcommand.
func parseGitHubRefKind(s string) (RefKind, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		s = string(RefKindBranch)
	}
	switch RefKind(s) {
	case RefKindBranch, RefKindTag, RefKindEnvironment, RefKindPullRequest:
		return RefKind(s), nil
	default:
		return "", fmt.Errorf("--ref-kind must be branch, tag, environment, or pull_request (got %q)", s)
	}
}

func init() {
	p := bootstrapCmd.PersistentFlags()
	p.StringSliceVar(&flagRoles, "role", nil, "Organisation role identity, slug, or name (repeatable; at least one --role or --policy required)")
	p.StringSliceVar(&flagPolicies, "policy", nil, "IAM policy identity, slug, or name (repeatable; at least one --role or --policy required)")
	p.StringSliceVar(&flagTrustedAudiences, "trusted-audience", nil, "JWT aud values to trust (repeatable; default: current context API URL, e.g. https://api.thalassa.cloud)")
	p.StringSliceVar(&flagScopes, "scope", nil, "Federated identity allowed scopes (default: api:read,api:write). Examples: api:read, api:write, kubernetes, objectStorage")
	p.StringVar(&flagProviderName, "provider-name", "", "Optional display name when creating the federated identity provider")
	p.StringVar(&flagProviderDesc, "provider-description", "", "Optional description when creating the federated identity provider")
	p.StringVar(&flagBootstrapName, "name", "", "Base name for the Thalassa service account and federated identity (federated identity becomes <name>-fi; default: wif-<platform>-<key>)")
	p.BoolVar(&flagDryRun, "dry-run", false, "Print planned changes without calling the API")
	p.BoolVar(&flagNoHints, "no-hints", false, "Do not print platform hints after bootstrap")

	_ = bootstrapCmd.RegisterFlagCompletionFunc("role", completion.CompleteIAMOrganisationRoleIdentityFlag)
	_ = bootstrapCmd.RegisterFlagCompletionFunc("policy", completion.CompleteIAMPolicyIdentityFlag)

	bootstrapCmd.AddCommand(bootstrapGitHubCmd, bootstrapGitLabCmd, bootstrapKubernetesCmd)
}
