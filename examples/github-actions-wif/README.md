# GitHub Actions workload identity federation

This example lets a GitHub Actions workflow manage Anthropic resources without a stored
Anthropic API key. Anthropic trusts GitHub's OIDC tokens, and the workflow exchanges one
for a short-lived Anthropic access token. The workload creates a vault; it does not run
an agent or call a model.

The example has two Pulumi projects:

| Directory | What it does | How it authenticates to Anthropic |
|---|---|---|
| [`configure/`](configure/Pulumi.yaml) | Registers GitHub as an issuer, creates a service account with access to a workspace, and adds a federation rule. Run it from an administrator's terminal. | An OAuth token with the `org:admin` scope. |
| [`workload/`](workload/Pulumi.yaml) | Runs in GitHub Actions, using the [workflow template](workload/workflow.yml) and the [token script](workload/get-github-oidc-token.sh). | A GitHub OIDC token, exchanged for a short-lived Anthropic token. |

Use a separate stack for each. The workflow never sees the administrator's credential.

## 1. Configure Anthropic

You need an existing workspace and an OAuth token with the `org:admin` scope. See
[admin access for the `ant` CLI](https://platform.claude.com/docs/en/cli-sdks-libraries/cli/authentication#admin-access).
Admin API keys can't manage federation.

```sh
cd configure
pulumi stack init setup
export ANTHROPIC_AUTH_TOKEN="$(ant auth print-credentials --profile admin --access-token)"
pulumi config set anthropic:organizationId YOUR_ORGANIZATION_ID
pulumi config set workspaceId YOUR_WORKSPACE_ID
```

Don't put the token in a workflow or in stack configuration. Unset it when you're done.

### Set the GitHub subject

Set `githubSubject` to the exact `sub` claim of the workflow's token. With
[immutable subject claims](https://docs.github.com/en/actions/reference/security/oidc#immutable-subject-claims),
the subject for the main branch includes the owner and repository IDs:

```sh
pulumi config set githubSubject 'repo:OWNER@OWNER_ID/REPOSITORY@REPOSITORY_ID:ref:refs/heads/main'
```

Repositories that use name-only subjects use `repo:OWNER/REPOSITORY:ref:refs/heads/main`
instead. Check your repository's OIDC settings.

Another branch, a pull request, or a deployment environment has a different subject.
`subjectPrefix` matches exactly unless it ends in `*`. Don't add a wildcard just to make
an exchange work.

### Deploy

The issuer finds GitHub's signing keys through OIDC discovery and checks `jti`, so each
GitHub token works only once. The rule grants `workspace:developer` in one workspace.

If your organization already has a GitHub issuer, import it first:

```sh
pulumi config set issuerName YOUR_EXISTING_ISSUER_NAME
pulumi import anthropic:index/federationIssuer:FederationIssuer github YOUR_EXISTING_ISSUER_ID --generate-code=false --protect=false
```

Don't import an issuer that another stack manages. Review the preview before changing a
shared issuer.

```sh
pulumi up
pulumi stack output
```

## 2. Run the workload in GitHub Actions

Create a Pulumi Cloud stack for the workload:

```sh
cd ../workload
pulumi stack init YOUR_ORG/github-actions-wif/ci
```

Set these repository variables. They are IDs, not secrets.

| Variable | Value |
|---|---|
| `ANTHROPIC_WIF_EXAMPLE_STACK` | The workload stack's full name, such as `YOUR_ORG/github-actions-wif/ci` |
| `ANTHROPIC_WIF_EXAMPLE_ORGANIZATION_ID` | Your organization ID |
| `ANTHROPIC_WIF_EXAMPLE_WORKSPACE_ID` | The `workspaceId` output |
| `ANTHROPIC_WIF_EXAMPLE_FEDERATION_RULE_ID` | The `federationRuleId` output |
| `ANTHROPIC_WIF_EXAMPLE_SERVICE_ACCOUNT_ID` | The `serviceAccountId` output |

Set the secret `PULUMI_ACCESS_TOKEN` so the workflow can use the Pulumi Cloud stack. No
Anthropic secret is needed.

Copy [`workload/workflow.yml`](workload/workflow.yml) to
`.github/workflows/anthropic-wif-example.yml`, merge it to `main`, and run
**Anthropic GitHub WIF example** on `main` with `command: up`.

### How the workload authenticates

The provider reads the federation settings from `ANTHROPIC_FEDERATION_RULE_ID`,
`ANTHROPIC_ORGANIZATION_ID`, `ANTHROPIC_SERVICE_ACCOUNT_ID`, and
`ANTHROPIC_IDENTITY_TOKEN_COMMAND`. For every token exchange, it runs the command, which
prints a fresh GitHub token. Each GitHub token works only once, so each exchange needs its
own. The command is split on whitespace and run without a shell.

If an exchange fails, check the
[authentication history](https://platform.claude.com/settings/workload-identity-federation?tab=history).
A `match_subject_prefix` failure means the token's subject differs from `githubSubject`.

## Clean up

Run the workflow with `command: destroy` to delete the vault. Then, if you no longer need
the federation setup, run `pulumi destroy` in `configure/` with an administrator token.

This archives the rule and the service account, and removes the service account from
the workspace. It doesn't delete the workspace. It keeps the issuer, because other
workloads may use it. Access tokens already issued stay valid until they expire.

See [Anthropic's GitHub Actions guide](https://platform.claude.com/docs/en/manage-claude/wif-providers/github-actions)
for more on how federation works.
