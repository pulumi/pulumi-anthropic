// Copyright 2024, Pulumi Corporation.  All rights reserved.
//go:build nodejs || all
// +build nodejs all

package examples

import (
	"path/filepath"
	"testing"

	"github.com/pulumi/pulumi/pkg/v3/testing/integration"
)

func TestAgentDelivery(t *testing.T) {
	base := getAnthropicOptions(t)
	opts := getJSBaseOptions(t).
		With(base).
		With(integration.ProgramTestOptions{
			Dir: filepath.Join(getCwd(t), "agent-delivery"),
			Config: map[string]string{
				"namePrefix":         uniqueName("pulumi-test"),
				"deletionProtection": "false",
			},
			Secrets: map[string]string{"githubToken": "unused-in-tests"},
		})

	integration.ProgramTest(t, &opts)
}
