// Copyright 2026, Pulumi Corporation.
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

// Package shim exposes the upstream provider's constructor, which lives in an internal package.
//
// This module is named under the upstream module's import path
// (github.com/anthropics/terraform-provider-anthropic/shim), which lets it import
// github.com/anthropics/terraform-provider-anthropic/internal. provider/go.mod points at it
// with a replace directive.
package shim

import (
	"github.com/anthropics/terraform-provider-anthropic/internal"
	"github.com/hashicorp/terraform-plugin-framework/provider"
)

// NewProvider returns a factory for the upstream terraform-plugin-framework provider.
func NewProvider(version string) func() provider.Provider {
	return internal.NewProvider(version)
}
