package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/thalassa-cloud/client-go/kubernetes"
	"github.com/thalassa-cloud/client-go/thalassa"
)

const (
	execCredentialAPIVersion = "client.authentication.k8s.io/v1"
	// defaultSessionLifetime is the lifetime requested for exec-plugin cluster sessions.
	defaultSessionLifetime = 5 * time.Minute
	// credentialExpirySkew refreshes the credential slightly before server-side expiry.
	credentialExpirySkew = 30 * time.Second
)

type execCredential struct {
	APIVersion string               `json:"apiVersion"`
	Kind       string               `json:"kind"`
	Status     execCredentialStatus `json:"status"`
}

type execCredentialStatus struct {
	Token               string     `json:"token"`
	ExpirationTimestamp *time.Time `json:"expirationTimestamp,omitempty"`
}

// WriteExecCredential fetches a cluster session token and writes kubectl ExecCredential JSON.
func WriteExecCredential(ctx context.Context, client thalassa.Client, clusterIdentity string, out io.Writer) error {
	sessionLifetime := defaultSessionLifetime
	session, err := client.Kubernetes().GetKubernetesClusterKubeconfigWithParams(ctx, clusterIdentity, kubernetes.KubeconfigParams{
		SessionLifetime: sessionLifetime,
	})
	if err != nil {
		return err
	}
	if session.Token == "" {
		return fmt.Errorf("cluster %q returned an empty session token", clusterIdentity)
	}

	expiresAt := execCredentialExpiration(time.Now().UTC(), sessionLifetime)
	credential := execCredential{
		APIVersion: execCredentialAPIVersion,
		Kind:       "ExecCredential",
		Status: execCredentialStatus{
			Token:               session.Token,
			ExpirationTimestamp: &expiresAt,
		},
	}

	encoder := json.NewEncoder(out)
	return encoder.Encode(credential)
}

// execCredentialExpiration returns when client-go should refresh the credential.
// Uses the requested session lifetime minus a small skew so refresh happens before
// the token dies on the server.
func execCredentialExpiration(now time.Time, sessionLifetime time.Duration) time.Time {
	skew := credentialExpirySkew
	if sessionLifetime > 0 && skew >= sessionLifetime {
		skew = sessionLifetime / 10
	}
	return now.Add(sessionLifetime - skew)
}

// ExecutablePath returns the absolute path to the current tcloud binary, falling back to argv0.
func ExecutablePath() string {
	path, err := os.Executable()
	if err == nil && path != "" {
		return path
	}
	if len(os.Args) > 0 && os.Args[0] != "" {
		return os.Args[0]
	}
	return "tcloud"
}
