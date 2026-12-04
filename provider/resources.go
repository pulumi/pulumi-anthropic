// Copyright 2016-2024, Pulumi Corporation.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package anthropic

import (
	"path"

	// Allow embedding bridge-metadata.json in the provider.
	_ "embed"

	// The upstream provider's constructor lives in an internal package. The shim module is named
	// under the upstream module's path, which Go's internal-package rule allows to import it.
	"github.com/anthropics/terraform-provider-anthropic/shim"

	pf "github.com/pulumi/pulumi-terraform-bridge/v3/pkg/pf/tfbridge"
	"github.com/pulumi/pulumi-terraform-bridge/v3/pkg/tfbridge"
	"github.com/pulumi/pulumi-terraform-bridge/v3/pkg/tfbridge/tokens"

	"github.com/pulumi/pulumi-anthropic/provider/pkg/version"
)

// all of the token components used below.
const (
	// This variable controls the default name of the package in the package
	// registries for nodejs and python:
	mainPkg = "anthropic"
	// modules:
	mainMod = "index" // the anthropic module
	betaMod = "beta_" // TF name prefix for the Anthropic API's beta surface; becomes the "beta" module
)

//go:embed cmd/pulumi-resource-anthropic/bridge-metadata.json
var metadata []byte

// upstreamLicense is the license of the upstream Terraform provider.
var upstreamLicense = tfbridge.Apache20LicenseType

// Provider returns additional overlaid schema and metadata associated with the provider.
func Provider() tfbridge.ProviderInfo {
	// Create a Pulumi provider mapping
	prov := tfbridge.ProviderInfo{
		// The upstream provider is written with terraform-plugin-framework, so it is bridged
		// with the PF shim. See
		// https://github.com/pulumi/pulumi-terraform-bridge/blob/master/docs/guides/new-pf-provider.md
		P: pf.ShimProvider(shim.NewProvider(version.Version)()),

		Name:    mainPkg,
		Version: version.Version,
		// DisplayName is a way to be able to change the casing of the provider name when being
		// displayed on the Pulumi registry
		DisplayName: "Anthropic",
		// Change this to your personal name (or a company name) that you would like to be shown in
		// the Pulumi Registry if this package is published there.
		Publisher: "Pulumi",
		// LogoURL is optional but useful to help identify your package in the Pulumi Registry
		// if this package is published there.
		//
		// You may host a logo on a domain you control or add an PNG logo (100x100) for your package
		// in your repository and use the raw content URL for that file as your logo URL.
		LogoURL: "https://raw.githubusercontent.com/pulumi/pulumi-anthropic/main/docs/logo.png",
		// PluginDownloadURL is an optional URL used to download the Provider
		// for use in Pulumi programs
		// e.g. https://github.com/org/pulumi-provider-name/releases/download/v${VERSION}/
		PluginDownloadURL: "",
		Description: "A Pulumi package for managing the Anthropic platform: Claude Managed Agents, " +
			"skills, workspaces, service accounts, workload identity federation, and more.",
		// category/cloud tag helps with categorizing the package in the Pulumi Registry.
		// For all available categories, see `Keywords` in
		// https://www.pulumi.com/docs/guides/pulumi-packages/schema/#package.
		Keywords: []string{mainPkg, "claude", "agents", "ai", "category/cloud"},
		License:  "Apache-2.0",
		// The upstream provider is Apache 2.0. Without this, the SDK READMEs say MPL 2.0.
		TFProviderLicense: &upstreamLicense,
		Homepage:          "https://www.pulumi.com",
		Repository:        "https://github.com/pulumi/pulumi-anthropic",
		// The GitHub Org for the provider - defaults to `terraform-providers`. Note that this should
		// match the TF provider module's require directive, not any replace directives.
		GitHubOrg: "anthropics",
		// The upstream submodule, with patches/ applied. Docs are read from here.
		UpstreamRepoPath: "./upstream",
		MetadataInfo:     tfbridge.NewProviderMetadata(metadata),
		DocRules:         docRules(),
		JavaScript: &tfbridge.JavaScriptInfo{
			// RespectSchemaVersion ensures the SDK is generated linking to the correct version of the provider.
			RespectSchemaVersion: true,
		},
		Python: &tfbridge.PythonInfo{
			// RespectSchemaVersion ensures the SDK is generated linking to the correct version of the provider.
			RespectSchemaVersion: true,
			// Enable modern PyProject support in the generated Python SDK.
			PyProject: struct{ Enabled bool }{true},
		},
		Golang: &tfbridge.GolangInfo{
			// Set where the SDK is going to be published to.
			ImportBasePath: path.Join(
				"github.com/pulumi/pulumi-anthropic/sdk/",
				tfbridge.GetModuleMajorVersion(version.Version),
				"go",
				mainPkg,
			),
			// Opt in to all available code generation features.
			GenerateResourceContainerTypes: true,
			GenerateExtraInputTypes:        true,
			// RespectSchemaVersion ensures the SDK is generated linking to the correct version of the provider.
			RespectSchemaVersion: true,
		},
		CSharp: &tfbridge.CSharpInfo{
			// RespectSchemaVersion ensures the SDK is generated linking to the correct version of the provider.
			RespectSchemaVersion: true,
			// Use a wildcard import so NuGet will prefer the latest possible version.
			PackageReferences: map[string]string{
				"Pulumi": "3.*",
			},
		},
	}

	// MustComputeTokens maps all resources and datasources from the upstream provider into Pulumi.
	//
	// Upstream names are flat (anthropic_<name>) except for the beta_ prefix, which marks the
	// Anthropic API's beta surface (client.beta.* in the SDKs). anthropic_beta_* items go into a
	// "beta" module (anthropic_beta_agent -> anthropic:beta:Agent); everything else goes into the
	// main module. This needs no maintenance as upstream adds resources.
	//
	// You shouldn't need to override anything, but if you do, use the [tfbridge.ProviderInfo.Resources]
	// and [tfbridge.ProviderInfo.DataSources].
	prov.MustComputeTokens(tokens.KnownModules("anthropic_", mainMod,
		[]string{betaMod}, tokens.MakeStandard(mainPkg)))

	prov.MustApplyAutoAliases()
	prov.SetAutonaming(255, "-")

	return prov
}
