package shared

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	clientiam "github.com/thalassa-cloud/client-go/iam"
)

func TestIsInteractiveAuthDisabledInCI(t *testing.T) {
	t.Setenv("CI", "true")
	t.Setenv("GITHUB_ACTIONS", "")
	assert.False(t, IsInteractiveAuth())

	t.Setenv("CI", "")
	t.Setenv("GITHUB_ACTIONS", "true")
	assert.False(t, IsInteractiveAuth())
}

func TestKeyValuePairsToMap(t *testing.T) {
	tests := []struct {
		name  string
		pairs []string
		want  map[string]string
	}{
		{name: "empty", pairs: nil, want: map[string]string{}},
		{name: "valid pairs", pairs: []string{"a=b", "c=d"}, want: map[string]string{"a": "b", "c": "d"}},
		{name: "trim", pairs: []string{" a = b "}, want: map[string]string{"a": "b"}},
		{name: "skip invalid", pairs: []string{"nope", "ok=yes"}, want: map[string]string{"ok": "yes"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := KeyValuePairsToMap(tt.pairs)
			assert.Equal(t, tt.want, got, "should match")
		})
	}
}

func TestPromptDestructiveUnlessForce_SkipsPromptWhenForce(t *testing.T) {
	proceed, err := PromptDestructiveUnlessForce(true, "will not print")
	assert.NoError(t, err, "should not error")
	assert.True(t, proceed, "should proceed")
}

func TestPromptStringFrom(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		defaultValue string
		want         string
		wantErr      bool
	}{
		{name: "uses input", input: "restored-db\n", defaultValue: "default", want: "restored-db"},
		{name: "uses default on empty", input: "\n", defaultValue: "default", want: "default"},
		{name: "eof without newline", input: "", defaultValue: "default", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := PromptStringFrom(strings.NewReader(tt.input), "Name", tt.defaultValue)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestParseAccessCredentialScopes(t *testing.T) {
	tests := []struct {
		name    string
		input   []string
		want    []clientiam.AccessCredentialsScope
		wantErr bool
	}{
		{
			name:  "nil",
			input: nil,
			want:  nil,
		},
		{
			name:  "empty slice",
			input: []string{},
			want:  nil,
		},
		{
			name:  "known scopes",
			input: []string{"api:read", "kubernetes"},
			want: []clientiam.AccessCredentialsScope{
				clientiam.AccessCredentialsScopeAPIRead,
				clientiam.AccessCredentialsScopeKubernetes,
			},
		},
		{
			name:  "unknown scopes pass through",
			input: []string{"dns", "  objectStorage  "},
			want: []clientiam.AccessCredentialsScope{
				clientiam.AccessCredentialsScope("dns"),
				clientiam.AccessCredentialsScopeObjectStorage,
			},
		},
		{
			name:    "empty value",
			input:   []string{""},
			wantErr: true,
		},
		{
			name:    "whitespace only",
			input:   []string{"   "},
			wantErr: true,
		},
		{
			name:    "empty among valid",
			input:   []string{"api:read", ""},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseAccessCredentialScopes(tt.input)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
