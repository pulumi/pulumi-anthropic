// Copyright 2024, Pulumi Corporation.  All rights reserved.
package examples

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/pulumi/pulumi/pkg/v3/engine"
	"github.com/pulumi/pulumi/pkg/v3/testing/integration"
	"github.com/stretchr/testify/require"
)

func getJSBaseOptions(t *testing.T) integration.ProgramTestOptions {
	t.Helper()
	sdk, err := filepath.Abs(filepath.Join("..", "sdk", "nodejs", "bin"))
	require.NoError(t, err)
	require.FileExists(t, filepath.Join(sdk, "package.json"), "run make install_nodejs_sdk first")
	return getBaseOptions(t).With(integration.ProgramTestOptions{
		Dependencies: []string{"@pulumi/anthropic"},
		PrePrepareProject: func(project *engine.Projinfo) error {
			// The standard harness links the local SDK after yarn install. Don't
			// require a registry version during that first step in the test copy.
			path := filepath.Join(project.Root, "package.json")
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			var manifest map[string]any
			if err := json.Unmarshal(raw, &manifest); err != nil {
				return err
			}
			if deps, ok := manifest["dependencies"].(map[string]any); ok {
				delete(deps, "@pulumi/anthropic")
			}
			raw, err = json.MarshalIndent(manifest, "", "  ")
			if err != nil {
				return err
			}
			return os.WriteFile(path, raw, 0o600)
		},
	})
}

func getPythonBaseOptions(t *testing.T) integration.ProgramTestOptions {
	t.Helper()
	sdk, err := filepath.Abs(filepath.Join("..", "sdk", "python", "bin"))
	require.NoError(t, err)
	require.FileExists(t, filepath.Join(sdk, "pyproject.toml"), "run make build_python first")
	return getBaseOptions(t).With(integration.ProgramTestOptions{
		Dependencies: []string{sdk},
		PrePrepareProject: func(project *engine.Projinfo) error {
			// The standard harness installs the local SDK in editable mode after
			// requirements.txt. Leave only the other requirements in the test copy.
			path := filepath.Join(project.Root, "requirements.txt")
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			var requirements []string
			for _, line := range strings.Split(string(raw), "\n") {
				if name, _, _ := strings.Cut(strings.TrimSpace(line), ">="); name != "pulumi-anthropic" {
					requirements = append(requirements, line)
				}
			}
			return os.WriteFile(path, []byte(strings.Join(requirements, "\n")), 0o600)
		},
	})
}

func getGoBaseOptions(t *testing.T) integration.ProgramTestOptions {
	t.Helper()
	goDepRoot := os.Getenv("PULUMI_GO_DEP_ROOT")
	if goDepRoot == "" {
		var err error
		goDepRoot, err = filepath.Abs("../..")
		require.NoError(t, err)
	}
	rootSdkPath, err := filepath.Abs("../sdk")
	require.NoError(t, err)

	base := getBaseOptions(t)
	baseJS := base.With(integration.ProgramTestOptions{
		Dependencies: []string{
			fmt.Sprintf("github.com/pulumi/pulumi-anthropic/sdk=%s", rootSdkPath),
		},
		Env: []string{
			fmt.Sprintf("PULUMI_GO_DEP_ROOT=%s", goDepRoot),
		},
	})

	return baseJS
}

func getCSBaseOptions(t *testing.T) integration.ProgramTestOptions {
	t.Helper()
	base := getBaseOptions(t)
	baseJS := base.With(integration.ProgramTestOptions{
		Dependencies: []string{
			"Pulumi.Anthropic",
		},
	})

	return baseJS
}

// getAnthropicOptions returns options for a test that creates real Anthropic resources. It
// skips the test unless ANTHROPIC_ORGANIZATION_ID is set; the credentials come from the
// environment, as the provider documents. The provider has no environment fallback for
// organizationId, so it is passed as config, with ANTHROPIC_WORKSPACE_ID when set.
func getAnthropicOptions(t *testing.T) integration.ProgramTestOptions {
	t.Helper()
	orgID := os.Getenv("ANTHROPIC_ORGANIZATION_ID")
	if orgID == "" {
		t.Skip("ANTHROPIC_ORGANIZATION_ID is not set")
	}
	config := map[string]string{"anthropic:organizationId": orgID}
	if workspaceID := os.Getenv("ANTHROPIC_WORKSPACE_ID"); workspaceID != "" {
		config["anthropic:workspaceId"] = workspaceID
	}
	return integration.ProgramTestOptions{Config: config}
}

// requireAdmin skips a test that needs an organization admin credential (the org:admin
// scope) unless ANTHROPIC_TEST_ADMIN=1. CI runs with a workspace-scoped credential and
// doesn't set it.
func requireAdmin(t *testing.T) {
	t.Helper()
	if os.Getenv("ANTHROPIC_TEST_ADMIN") != "1" {
		t.Skip("needs an organization admin credential; set ANTHROPIC_TEST_ADMIN=1 to run")
	}
}

func getAnthropicAdminOptions(t *testing.T) (integration.ProgramTestOptions, string) {
	t.Helper()
	requireAdmin(t)
	base := getAnthropicOptions(t)
	// A workspace can be a resource input, but not a provider pin for org-level OAuth.
	delete(base.Config, "anthropic:workspaceId")
	token := os.Getenv("ANTHROPIC_ADMIN_OAUTH_KEY")
	if token == "" {
		token = os.Getenv("ANTHROPIC_AUTH_TOKEN")
	}
	require.NotEmpty(t, token, "set ANTHROPIC_ADMIN_OAUTH_KEY or ANTHROPIC_AUTH_TOKEN to an org:admin OAuth token")
	base.Env = []string{"ANTHROPIC_API_KEY=", "ANTHROPIC_AUTH_TOKEN=" + token}
	return base, token
}

// uniqueName returns a name that is unique to this test run, so that parallel and
// repeated runs don't collide on names that must be unique in an organization.
func uniqueName(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano()%1_000_000_000)
}

func getCwd(t *testing.T) string {
	cwd, err := os.Getwd()
	if err != nil {
		t.FailNow()
	}

	return cwd
}

func getBaseOptions(t *testing.T) integration.ProgramTestOptions {
	t.Helper()
	binPath, err := filepath.Abs("../bin")
	if err != nil {
		t.Fatal(err)
	}
	require.FileExists(t, filepath.Join(binPath, "pulumi-resource-anthropic"), "run make provider first")
	return integration.ProgramTestOptions{
		LocalProviders: []integration.LocalDependency{
			{
				Package: "anthropic",
				Path:    binPath,
			},
		},
	}
}
