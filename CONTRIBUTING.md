# Contributing to the Pulumi ecosystem

Do you want to contribute to Pulumi? Awesome! We are so happy to have you.
We have a few tips and housekeeping items to help you get up and running.

## Code of Conduct

Please make sure to read and observe our [Code of Conduct](./CODE-OF-CONDUCT.md)

## Community Expectations

Please read about our [contribution guidelines here.](https://github.com/pulumi/pulumi/blob/master/CONTRIBUTING.md#communications)

## Setting up your development environment

### Pulumi prerequisites

Please refer to the [main Pulumi repo](https://github.com/pulumi/pulumi/)'s [CONTRIBUTING.md file](
https://github.com/pulumi/pulumi/blob/master/CONTRIBUTING.md#developing) for details on how to get set up with Pulumi.

## Committing Generated Code

You must generate and check in the SDKs on each pull request containing a code change, e.g. adding a new resource to `resources.go`.

1. Run `make build_sdks` from the root of this repository
1. Open a pull request containing all changes
1. *Note:* If a large number of seemingly-unrelated diffs are produced by `make build_sdks` (for example, lots of changes to comments unrelated to the change you are making), ensure that the latest dependencies for the provider are installed by running `go mod tidy` in the `provider/` directory of this repository.

## Running Integration Tests

The example tests in `examples/` create and destroy real Anthropic resources. They skip
unless `ANTHROPIC_ORGANIZATION_ID` is set. To run them:

1. Run `make provider`, then `make install_nodejs_sdk` for Node.js or `make build_python`
   for Python. As in other bridged providers, tests use the provider in `bin/`, link
   the compiled Node.js SDK with Yarn, and install the local Python SDK in editable mode.
   The harness removes the registry dependency only from its test copies, so no published
   Anthropic SDK is required.
1. Set a credential, such as `ANTHROPIC_API_KEY`, and `ANTHROPIC_ORGANIZATION_ID`. Set
   `ANTHROPIC_WORKSPACE_ID` for tests that need a workspace.
1. Run `make test TESTTAGS=nodejs GOTESTARGS='-count=1 -run ^TestAgentDelivery$'`, with
   the tag and test name for the language you test.

Admin tests skip unless `ANTHROPIC_TEST_ADMIN=1`. They require an `org:admin` OAuth
credential in `ANTHROPIC_ADMIN_OAUTH_KEY` or `ANTHROPIC_AUTH_TOKEN`, not an Admin API key.
`TestGitHubActionsWIFPreview` needs no credentials and never calls Anthropic.
