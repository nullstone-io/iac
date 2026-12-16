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
