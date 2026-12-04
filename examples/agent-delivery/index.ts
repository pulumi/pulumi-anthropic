import * as fs from "fs";
import * as pulumi from "@pulumi/pulumi";
import * as anthropic from "@pulumi/anthropic";

const config = new pulumi.Config();
const prefix = config.get("namePrefix") ?? "triage";
const deletionProtection = config.getBoolean("deletionProtection") ?? true;

// A custom skill. The top-level directory must match the `name` in SKILL.md. Editing
// SKILL.md publishes a new skill version on the next `pulumi up`.
const triage = new anthropic.Skill("triage", {
    deletionProtection,
    files: [{
        path: "issue-triage/SKILL.md",
        content: fs.readFileSync("skills/issue-triage/SKILL.md", "utf8"),
    }],
});

// The sandbox sessions run in: network access limited to GitHub.
const environment = new anthropic.beta.Environment("sandbox", {
    name: `${prefix}-sandbox`,
    deletionProtection,
    config: {
        cloud: {
            networking: {
                limited: {
                    allowedHosts: ["github.com", "api.github.com"],
                    allowMcpServers: true,
                },
            },
        },
    },
});

// GitHub credentials for the MCP server, kept in a vault rather than in the agent.
const githubMcpUrl = "https://api.githubcopilot.com/mcp/";
const vault = new anthropic.beta.Vault("github", { displayName: `${prefix}-github`, deletionProtection });
new anthropic.beta.VaultCredential("github-token", {
    vaultId: vault.id,
    displayName: "GitHub MCP token",
    auth: {
        staticBearer: {
            mcpServerUrl: githubMcpUrl,
            // The token is write-only: it is sent to Anthropic but not read back.
            // Bump tokenWoVersion to send a new token.
            tokenWo: config.requireSecret("githubToken"),
            tokenWoVersion: 1,
        },
    },
});

// The agent. Every change to its configuration creates a new version.
const agent = new anthropic.beta.Agent("triage", {
    name: `${prefix}-agent`,
    deletionProtection,
    model: { id: "claude-opus-5-5" },
    system: "You triage GitHub issues for the pulumi/pulumi repository.",
    mcpServers: [{ url: { name: "github", url: githubMcpUrl } }],
    tools: [
        { agentToolset20260401: { defaultConfig: { permissionPolicy: "always_allow" } } },
        { mcpToolset: { mcpServerName: "github" } },
    ],
    skills: [{ custom: { skillId: triage.id, version: triage.latestVersionId } }],
});

const deploymentArgs = {
    environmentId: environment.id,
    vaultIds: [vault.id],
    initialEvents: [{
        userMessage: { contents: [{ text: { text: "Triage the issues opened in the last hour." } }] },
    }],
    // A schedule starts sessions automatically. Leave it off to try the configuration.
    schedule: config.getBoolean("enableSchedule")
        ? { cron: { expression: "0 * * * *", timezone: "UTC" } }
        : undefined,
};

// The canary always runs the newest agent version.
new anthropic.beta.Deployment("canary", {
    ...deploymentArgs,
    name: `${prefix}-canary`,
    agent: { agent: { id: agent.id, version: agent.version } },
});

// Stable stays on a pinned version. Promote a version by setting stableVersion.
new anthropic.beta.Deployment("stable", {
    ...deploymentArgs,
    name: `${prefix}-stable`,
    agent: { agent: { id: agent.id, version: config.getNumber("stableVersion") ?? agent.version } },
});

export const agentId = agent.id;
export const agentVersion = agent.version;
