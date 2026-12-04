# Anthropic Resource Provider

The Anthropic Resource Provider lets you manage [Anthropic](https://www.anthropic.com) platform resources:
Claude Managed Agents, skills, workspaces, service accounts, workload identity federation,
and more.

This provider is built from the
[Anthropic Terraform provider](https://github.com/anthropics/terraform-provider-anthropic).

## Installing

This package is available for several languages/platforms:

### Node.js (JavaScript/TypeScript)

To use from JavaScript or TypeScript in Node.js, install using either `npm`:

```bash
npm install @pulumi/anthropic
```

or `yarn`:

```bash
yarn add @pulumi/anthropic
```

### Python

To use from Python, install using `pip`:

```bash
pip install pulumi_anthropic
```

### Go

To use from Go, use `go get` to grab the latest version of the library:

```bash
go get github.com/pulumi/pulumi-anthropic/sdk/go/...
```

### .NET

To use from .NET, install using `dotnet add package`:

```bash
dotnet add package Pulumi.Anthropic
```

### Java

To use from Java, add `com.pulumi:anthropic` to your Maven or Gradle dependencies.

## Configuration

Set `anthropic:organizationId` to your organization's ID. The provider stops if the
credentials belong to another organization. To use a workspace-scoped credential, set
`anthropic:workspaceId`.

The provider uses the first of these credentials that is set:

1. `anthropic:apiKey`, `anthropic:authToken`, or `anthropic:profile`
2. `ANTHROPIC_API_KEY`
3. `ANTHROPIC_AUTH_TOKEN`
4. The [`ant` CLI](https://platform.claude.com/docs/en/cli-sdks-libraries/cli/quickstart) profile named by `ANTHROPIC_PROFILE`
5. Workload identity federation, set with `ANTHROPIC_FEDERATION_RULE_ID`,
   `ANTHROPIC_ORGANIZATION_ID`, and `ANTHROPIC_IDENTITY_TOKEN_FILE` or
   `ANTHROPIC_IDENTITY_TOKEN_COMMAND`
6. The `ant` CLI's active profile

The provider can also manage resources on Amazon Bedrock and Google Cloud. See the
[provider docs](https://www.pulumi.com/registry/packages/anthropic/)
for every option and the credential each resource needs.

## Reference

For detailed reference documentation, please visit [the Pulumi registry](https://www.pulumi.com/registry/packages/anthropic/api-docs/).
