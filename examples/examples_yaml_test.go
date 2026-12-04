// Copyright 2026, Pulumi Corporation.  All rights reserved.
// YAML programs need no SDK, and CI has no yaml test leg, so these run with the Go tests.
//go:build go || all
// +build go all

package examples

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/pulumi/pulumi/pkg/v3/engine"
	"github.com/pulumi/pulumi/pkg/v3/testing/integration"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

const githubIssuerURL = "https://token.actions.githubusercontent.com"

func TestWorkloadIdentity(t *testing.T) {
	base, token := getAnthropicAdminOptions(t)
	workspaceID := os.Getenv("ANTHROPIC_WORKSPACE_ID")
	if workspaceID == "" {
		t.Skip("ANTHROPIC_WORKSPACE_ID is not set")
	}
	clientOptions := []option.RequestOption{
		option.WithoutEnvironmentDefaults(), option.WithAuthToken(token),
		option.WithHeader("anthropic-beta", "oauth-2025-04-20"),
	}
	if baseURL := os.Getenv("ANTHROPIC_BASE_URL"); baseURL != "" {
		clientOptions = append(clientOptions, option.WithBaseURL(baseURL))
	}
	client := anthropic.NewClient(clientOptions...)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	issuerID, err := findGitHubIssuer(ctx, client)
	require.NoError(t, err, "look up the active GitHub federation issuer")
	if issuerID == "" {
		t.Log("No active GitHub issuer found; the test will create its own")
	} else {
		t.Log("Reusing the active GitHub issuer without taking ownership")
	}

	name := uniqueName("pulumi-test")
	test := getBaseOptions(t).
		With(base).
		With(integration.ProgramTestOptions{
			Dir: filepath.Join(getCwd(t), "workload-identity"),
			Config: map[string]string{
				"namePrefix":  name,
				"repository":  "pulumi-test/" + name,
				"workspaceId": workspaceID,
			},
			PrePrepareProject: func(project *engine.Projinfo) error {
				return prepareWorkloadIdentity(filepath.Join(project.Root, "Pulumi.yaml"), issuerID)
			},
		})

	integration.ProgramTest(t, &test)
}

// An empty ID means there is no active issuer; a lookup failure must not trigger creation.
func findGitHubIssuer(ctx context.Context, client anthropic.Client) (string, error) {
	issuers := client.Organization.Federation.Issuers.ListAutoPaging(ctx, anthropic.OrganizationFederationIssuerListParams{})
	for issuers.Next() {
		issuer := issuers.Current()
		if issuer.IssuerURL == githubIssuerURL && issuer.ArchivedAt.IsZero() {
			if issuer.ID == "" {
				return "", fmt.Errorf("GitHub federation issuer has no ID")
			}
			return issuer.ID, nil
		}
	}
	return "", issuers.Err()
}

// Change only the integration harness's copy of the example. Pulumi's `get` reads
// an external resource without taking ownership, including during stack destroy.
func prepareWorkloadIdentity(path, issuerID string) error {
	var program struct {
		Resources map[string]struct {
			Type       string         `yaml:"type"`
			Properties map[string]any `yaml:"properties,omitempty"`
			Get        map[string]any `yaml:"get,omitempty"`
			Other      map[string]any `yaml:",inline"`
		} `yaml:"resources"`
		Other map[string]any `yaml:",inline"`
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := yaml.Unmarshal(raw, &program); err != nil {
		return err
	}
	for _, name := range []string{"github", "deployer", "mainBranch"} {
		resource := program.Resources[name]
		if resource.Properties == nil {
			return fmt.Errorf("expected properties on workload identity resource %q", name)
		}
		if name == "github" && issuerID != "" {
			resource.Properties = nil
			resource.Get = map[string]any{"id": issuerID}
		} else {
			// The test owns this resource and needs to be able to tear it down.
			resource.Properties["deletionProtection"] = false
		}
		program.Resources[name] = resource
	}
	raw, err = yaml.Marshal(program)
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o600)
}

func TestPrepareWorkloadIdentity(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("workload-identity", "Pulumi.yaml"))
	require.NoError(t, err)
	for name, issuerID := range map[string]string{"create": "", "reuse": "fdis_example"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "Pulumi.yaml")
			require.NoError(t, os.WriteFile(path, source, 0o600))
			require.NoError(t, prepareWorkloadIdentity(path, issuerID))
			raw, err := os.ReadFile(path)
			require.NoError(t, err)
			var program struct {
				Resources map[string]struct {
					Properties map[string]any `yaml:"properties"`
					Get        map[string]any `yaml:"get"`
				} `yaml:"resources"`
			}
			require.NoError(t, yaml.Unmarshal(raw, &program))
			issuer := program.Resources["github"]
			if issuerID == "" {
				require.Empty(t, issuer.Get)
				require.Equal(t, githubIssuerURL, issuer.Properties["issuerUrl"])
				require.Equal(t, false, issuer.Properties["deletionProtection"])
			} else {
				require.Empty(t, issuer.Properties)
				require.Equal(t, map[string]any{"id": issuerID}, issuer.Get)
			}
			require.Equal(t, "${github.id}", program.Resources["mainBranch"].Properties["issuerId"])
		})
	}
}

// TestGitHubActionsWIFPreview previews both github-actions-wif projects with made-up
// configuration and no credentials. It never runs an update, and it fails if the provider
// sends any request to Anthropic, so it runs everywhere, including CI.
func TestGitHubActionsWIFPreview(t *testing.T) {
	for dir, config := range map[string]map[string]string{
		"configure": {
			"workspaceId":   "wrkspc_01preview",
			"githubSubject": "repo:example@123/demo@456:ref:refs/heads/main",
		},
		// The provider refuses workspaceId when organizationId is "unchecked", so the
		// workload preview leaves it out.
		"workload": {},
	} {
		t.Run(dir, func(t *testing.T) {
			var requests atomic.Int64
			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				t.Errorf("unexpected request to Anthropic: %s %s", r.Method, r.URL.Path)
				w.WriteHeader(http.StatusInternalServerError)
			}))
			t.Cleanup(api.Close)

			// "unchecked" skips the organization check, which would call the API.
			config["anthropic:organizationId"] = "unchecked"
			test := getBaseOptions(t).With(integration.ProgramTestOptions{
				Dir:    filepath.Join(getCwd(t), "github-actions-wif", dir),
				Config: config,
				Env: []string{
					"ANTHROPIC_BASE_URL=" + api.URL,
					"ANTHROPIC_API_KEY=sk-ant-preview-only",
					"ANTHROPIC_CONFIG_DIR=" + t.TempDir(),
					// Clear every other credential source, including CI's federation.
					"ANTHROPIC_AUTH_TOKEN=",
					"ANTHROPIC_PROFILE=",
					"ANTHROPIC_IDENTITY_TOKEN_COMMAND=",
					"ANTHROPIC_IDENTITY_TOKEN_FILE=",
					"ANTHROPIC_IDENTITY_TOKEN=",
					"ANTHROPIC_FEDERATION_RULE_ID=",
					"ANTHROPIC_ORGANIZATION_ID=",
					"ANTHROPIC_SERVICE_ACCOUNT_ID=",
					"ANTHROPIC_WORKSPACE_ID=",
				},
				SkipUpdate:             true,
				SkipRefresh:            true,
				SkipExportImport:       true,
				SkipEmptyPreviewUpdate: true,
			})

			integration.ProgramTest(t, &test)
			if n := requests.Load(); n != 0 {
				t.Errorf("the provider sent %d requests to Anthropic, want 0", n)
			}
		})
	}
}
