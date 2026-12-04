import pulumi
import pulumi_anthropic as anthropic

config = pulumi.Config()
team = config.get("team") or "research"
deletion_protection = config.get_bool("deletionProtection") is not False

# A workspace per team, with its inference kept in the US.
workspace = anthropic.Workspace(
    "workspace",
    name=team,
    deletion_protection=deletion_protection,
    display_color="#6C5BB9",
    tags={"team": team, "managed-by": "pulumi"},
    data_residency={"allowed_inference_geos": ["us"], "default_inference_geo": "us"},
)

# A monthly spend limit for the workspace, in cents. Managing spend limits through the
# API is an early-access feature that must be turned on for the organization, so this
# is opt-in: set monthlyLimitCents to use it.
monthly_limit = config.get("monthlyLimitCents")
if monthly_limit:
    anthropic.beta.SpendLimit(
        "monthly-limit",
        scope={"workspace": {"workspace_id": workspace.id}},
        period="monthly",
        amount=monthly_limit,
    )

# A service account for the team's CI, able to develop in the workspace.
ci = anthropic.ServiceAccount(
    "ci",
    name=f"{team}-ci",
    deletion_protection=deletion_protection,
    description=f"CI automation for {team}.",
)
anthropic.WorkspaceServiceAccount(
    "ci-access",
    workspace_id=workspace.id,
    service_account_id=ci.id,
    workspace_role="workspace_developer",
)

# Existing organization members, by user ID, with their workspace roles.
for user_id, role in (config.get_object("members") or {}).items():
    anthropic.WorkspaceMember(
        f"member-{user_id}",
        workspace_id=workspace.id,
        user_id=user_id,
        workspace_role=role,
    )

org = anthropic.get_organization()
pulumi.export("organization", org.name)
pulumi.export("workspaceId", workspace.id)
pulumi.export("serviceAccountId", ci.id)
