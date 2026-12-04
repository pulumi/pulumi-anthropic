// Copyright 2024, Pulumi Corporation.  All rights reserved.
//go:build python || all
// +build python all

package examples

import (
	"path/filepath"
	"testing"

	"github.com/pulumi/pulumi/pkg/v3/testing/integration"
)

func TestOrgBootstrap(t *testing.T) {
	base, _ := getAnthropicAdminOptions(t)
	test := getPythonBaseOptions(t).
		With(base).
		With(integration.ProgramTestOptions{
			Dir: filepath.Join(getCwd(t), "org-bootstrap"),
			Config: map[string]string{
				"team":               uniqueName("pulumi-test"),
				"deletionProtection": "false",
			},
		})

	integration.ProgramTest(t, &test)
}
