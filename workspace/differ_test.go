package workspace

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/nullstone-io/go-api-client.v0/types"
)

func TestDiffWorkspaceConfig_ModuleVersion(t *testing.T) {
	tests := []struct {
		name string
		cur  types.WorkspaceConfig
		des  types.WorkspaceConfig
		want bool
	}{
		{
			name: "same module and version",
			cur:  types.WorkspaceConfig{Source: "nullstone/aws-fargate-service", SourceVersion: "0.1.0"},
			des:  types.WorkspaceConfig{Source: "nullstone/aws-fargate-service", SourceVersion: "0.1.0"},
			want: false,
		},
		{
			name: "version changed",
			cur:  types.WorkspaceConfig{Source: "nullstone/aws-fargate-service", SourceVersion: "0.1.0"},
			des:  types.WorkspaceConfig{Source: "nullstone/aws-fargate-service", SourceVersion: "0.2.0"},
			want: true,
		},
		{
			name: "module changed with a different version",
			cur:  types.WorkspaceConfig{Source: "nullstone/aws-fargate-service", SourceVersion: "0.1.0"},
			des:  types.WorkspaceConfig{Source: "nullstone/aws-lambda-container", SourceVersion: "0.9.0"},
			want: true,
		},
		{
			name: "module changed with the same version",
			cur:  types.WorkspaceConfig{Source: "nullstone/aws-fargate-service", SourceVersion: "0.1.0"},
			des:  types.WorkspaceConfig{Source: "nullstone/aws-lambda-container", SourceVersion: "0.1.0"},
			want: true,
		},
		{
			name: "no current module",
			cur:  types.WorkspaceConfig{},
			des:  types.WorkspaceConfig{Source: "nullstone/aws-fargate-service", SourceVersion: "0.1.0"},
			want: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			changes := DiffWorkspaceConfig(test.cur, test.des).ToSlice()
			if !test.want {
				assert.Empty(t, changes)
				return
			}
			require.Len(t, changes, 1)
			got := changes[0]
			assert.Equal(t, types.ChangeTypeModuleVersion, got.ChangeType)
			assert.Equal(t, types.ChangeActionUpdate, got.Action)
			current, ok := got.Current.(types.ModuleConfig)
			require.True(t, ok)
			desired, ok := got.Desired.(types.ModuleConfig)
			require.True(t, ok)
			assert.Equal(t, test.cur.Source, current.Source)
			assert.Equal(t, test.des.Source, desired.Source)
			assert.Equal(t, test.des.SourceVersion, desired.SourceVersion)
		})
	}
}

func TestDiffWorkspaceConfig_EnvVariables(t *testing.T) {
	const arn = "arn:aws:secretsmanager:us-east-1:123456789012:secret:prod/api-key-AbCdEf"
	const otherArn = "arn:aws:secretsmanager:us-east-1:123456789012:secret:prod/other-key-GhIjKl"

	// redactedSecret is how the API returns an env variable whose value is a secret reference
	redactedSecret := func(id string) types.EnvVariable {
		identity := types.ParseSecretIdentity(id)
		return types.EnvVariable{Sensitive: true, Redacted: true, Secret: &identity}
	}
	secretRef := func(id string) string { return "{{ secret(" + id + ") }}" }

	gcpSecret := redactedSecret("api-key")
	gcpSecret.Secret.ApplyDefaultLocation(types.SecretLocation{Platform: types.SecretLocationPlatformGcp, GcpProjectId: "acme"})

	tests := []struct {
		name string
		cur  types.EnvVariable
		des  types.EnvVariable
		want bool
	}{
		{
			name: "same plain value",
			cur:  types.EnvVariable{Value: "a"},
			des:  types.EnvVariable{Value: "a"},
			want: false,
		},
		{
			name: "plain value changed",
			cur:  types.EnvVariable{Value: "a"},
			des:  types.EnvVariable{Value: "b"},
			want: true,
		},
		{
			name: "sensitive flag changed",
			cur:  types.EnvVariable{Value: "a"},
			des:  types.EnvVariable{Value: "a", Sensitive: true},
			want: true,
		},
		{
			name: "redacted secret and a reference to the same secret",
			cur:  redactedSecret(arn),
			des:  types.EnvVariable{Value: secretRef(arn)},
			want: false,
		},
		{
			name: "same secret, reference marked sensitive",
			cur:  redactedSecret(arn),
			des:  types.EnvVariable{Value: secretRef(arn), Sensitive: true},
			want: false,
		},
		{
			name: "same secret, reference written without spaces",
			cur:  redactedSecret(arn),
			des:  types.EnvVariable{Value: "{{secret(" + arn + ")}}"},
			want: false,
		},
		{
			name: "reference to a different secret",
			cur:  redactedSecret(arn),
			des:  types.EnvVariable{Value: secretRef(otherArn)},
			want: true,
		},
		{
			name: "secret replaced by a plain value",
			cur:  redactedSecret(arn),
			des:  types.EnvVariable{Value: "plain"},
			want: true,
		},
		{
			name: "secret left untouched",
			cur:  redactedSecret(arn),
			des:  redactedSecret(arn),
			want: false,
		},
		{
			name: "bare name matches the secret the environment located",
			cur:  gcpSecret,
			des:  types.EnvVariable{Value: secretRef("api-key")},
			want: false,
		},
		{
			name: "bare name of a different secret",
			cur:  gcpSecret,
			des:  types.EnvVariable{Value: secretRef("other-key")},
			want: true,
		},
		{
			name: "redacted sensitive value that is not a secret reference",
			cur:  types.EnvVariable{Sensitive: true, Redacted: true},
			des:  types.EnvVariable{Value: secretRef(arn)},
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cur := types.WorkspaceConfig{EnvVariables: types.EnvVariables{"KEY": tt.cur}}
			des := types.WorkspaceConfig{EnvVariables: types.EnvVariables{"KEY": tt.des}}
			changes := DiffWorkspaceConfig(cur, des).ToSlice()
			if !tt.want {
				assert.Empty(t, changes)
				return
			}
			require.Len(t, changes, 1)
			assert.Equal(t, types.ChangeTypeEnvVariable, changes[0].ChangeType)
			assert.Equal(t, types.ChangeActionUpdate, changes[0].Action)
			assert.Equal(t, "KEY", changes[0].Identifier)
		})
	}
}
