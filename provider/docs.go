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

package anthropic

import (
	"bytes"
	"regexp"
	"strings"

	"github.com/pulumi/pulumi-terraform-bridge/v3/pkg/tfbridge"
)

// docRules returns the docs edit rules for the provider.
//
// The rules for index.md (the registry's installation page) run before the bridge's default
// rules, so they see upstream's markdown as written: the defaults strip every link whose URL
// mentions Terraform but keep its text, which would otherwise leave sentences pointing at
// nothing. The rules work on whole sections and link URLs where possible, so that upstream
// rewording doesn't silently defeat them; the few exact-phrase rules become no-ops if upstream
// rewords those phrases.
func docRules() *tfbridge.DocRuleInfo {
	return &tfbridge.DocRuleInfo{
		EditRules: func(defaults []tfbridge.DocsEdit) []tfbridge.DocsEdit {
			return append([]tfbridge.DocsEdit{{Path: "index.md", Edit: editIndex}}, defaults...)
		},
	}
}

// terraformDocsLink matches a markdown link to documentation that only applies to Terraform.
var terraformDocsLink = regexp.MustCompile(
	`\[[^\]]*\]\((?:https://platform\.claude\.com/[^)]*/sdks/terraform[^)]*|https://developer\.hashicorp\.com/[^)]*)\)`)

// hclAssignment matches an HCL assignment in inline code, such as `platform = "bedrock"`.
var hclAssignment = regexp.MustCompile("`([a-z_]+) = \"([^\"`]+)\"`")

// pulumiSecurity replaces upstream's Security section, which is about Terraform plans,
// ephemeral variables, provisioners, and lock files. Each list item is one Markdown line.
//
//nolint:lll
const pulumiSecurity = `## Security

- **State.** Pulumi state contains your configuration, including system prompts, tool schemas, memory content, and inline skill files. Only values marked as secrets are encrypted. Mark sensitive values as [secrets](https://www.pulumi.com/docs/iac/concepts/secrets/), and restrict access to your state backend.
- **Secrets.** Pass credentials, such as vault credential secrets, as Pulumi secrets: for example, with ` + "`pulumi config set --secret`" + `.
- **MCP server URLs.** State contains the MCP server URLs of every agent that Pulumi reads, including the agents that the beta ` + "`getAgents`" + ` function lists. Put tokens in a vault credential instead of the URL.
- **Credentials on the machine.** Your Pulumi program and the other providers it uses run with the Anthropic credentials in your environment and in ` + "`~/.config/anthropic`" + `. Run only programs and packages that you trust.
- **Least privilege.** Prefer workload identity federation or a key scoped to one workspace. With an organization-level credential, pin the versions of the packages and plugins your program uses, and review changes to them.
`

func editIndex(_ string, content []byte) ([]byte, error) {
	s := string(content)

	// The bridge generates a Pulumi installation section; upstream's is about Terraform.
	s = removeSection(s, "Installation")
	s = replaceSection(s, "Security", pulumiSecurity)

	// Drop lines whose purpose is to point at Terraform-only documentation.
	s = removeLines(s, func(line string) bool {
		return terraformDocsLink.MatchString(line) && !strings.HasPrefix(strings.TrimSpace(line), "-")
	})

	// Send feedback about this package to the Pulumi repository.
	s = strings.ReplaceAll(s,
		"https://github.com/anthropics/terraform-provider-anthropic/issues",
		"https://github.com/pulumi/pulumi-anthropic/issues")

	s = strings.ReplaceAll(s, "or `profile` in the block", "or `profile` in the provider configuration")
	s = strings.ReplaceAll(s, "`terraform state rm`", "`pulumi state delete`")
	s = strings.ReplaceAll(s,
		"It defaults to `default`, so adding or removing `workspace_id = \"default\"` changes nothing.",
		"It defaults to `default`.")
	s = hclAssignment.ReplaceAllString(s, "`$1` set to `$2`")
	s = strings.ReplaceAll(s, "Set `platform` set to ", "Set `platform` to ")

	return []byte(s), nil
}

// sectionBounds returns the byte range of the level-2 section whose header text is header,
// from its header line up to the next level-1 or level-2 header (or the end of the document).
func sectionBounds(s, header string) (start, end int, ok bool) {
	lines := strings.SplitAfter(s, "\n")
	offset, start := 0, -1
	for _, line := range lines {
		trimmed := strings.TrimRight(line, "\r\n")
		if start < 0 {
			if trimmed == "## "+header {
				start = offset
			}
		} else if strings.HasPrefix(trimmed, "## ") || strings.HasPrefix(trimmed, "# ") ||
			strings.HasPrefix(trimmed, "<!-- schema generated by tfplugindocs") {
			return start, offset, true
		}
		offset += len(line)
	}
	if start < 0 {
		return 0, 0, false
	}
	return start, len(s), true
}

func removeSection(s, header string) string {
	return replaceSection(s, header, "")
}

func replaceSection(s, header, replacement string) string {
	start, end, ok := sectionBounds(s, header)
	if !ok {
		return s
	}
	if replacement != "" && !strings.HasSuffix(replacement, "\n\n") {
		replacement += "\n"
	}
	return s[:start] + replacement + s[end:]
}

func removeLines(s string, drop func(line string) bool) string {
	var b bytes.Buffer
	for _, line := range strings.SplitAfter(s, "\n") {
		if !drop(line) {
			b.WriteString(line)
		}
	}
	return b.String()
}
