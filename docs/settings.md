# Settings and workspaces

A setting belongs to one of three scopes, and each scope has a URL of its own: the instance at `/settings`, a workspace at `/w/<workspace>/settings`, a user at `/users/<name>/settings`. The main pages live where their workspace puts them: the root's carry no prefix, `/inventory`, `/workflows`, `/threads`, `/artifacts` and `/schedules`, and a named workspace groups its own under `/w/<workspace>/`. A link names its workspace. A page can be bookmarked or shared without losing it.

The URL names the workspace **folder** (`malta`). Workspace IDs stay internal: they are the keys of `secret.workspace_id`, `project.workspace_id` and `key_info.scope`.

## Routes

| Page | Path |
|---|---|
| Dashboard | `/`, `/w/<workspace>` |
| Inventory, workflows, threads, artifacts, schedules | `/<page>` at the root and `/w/<workspace>/<page>` in a named workspace, and their sub-pages |
| Instance settings | `/settings` and its steps |
| Instance keys, secrets | `/settings/keys`, `/settings/secrets` |
| Workspaces list and add, and add a project | `/settings/workspaces`, `/settings/workspaces/new`, `/settings/workspaces/projects/new` |
| Workspace settings | `/w/<workspace>/settings` |
| Workspace secrets | `/w/<workspace>/settings/secrets` |
| Add a project, edit a project | `/w/<workspace>/settings/projects/new`, `/w/<workspace>/settings/projects/<rest...>`; at the root `/settings/workspaces/projects/new`, `/settings/workspaces/projects/<rest...>` |
| User settings | `/users/<name>/settings` |
| User profile, edit | `/users/<name>`, `/users/<name>/edit` |

The root's four lists are the workspace-scoped pages of the instance and carry no prefix; a named workspace's are under `/w/<workspace>/`. There is no `/w/internal` copy. `/` is the instance dashboard and names no workspace. It shows the workspace picker as a count, with no workspace or project selected. `/w/<workspace>` is the same dashboard for a named workspace. The current workspace is the folder a `/w/` path names or the folder a `/f/` page belongs to, and none on the instance. The workspace name in the header picker links to its dashboard; the arrow beside it opens the list of workspaces to switch to. Choosing one writes the reader's choice with `PUT /api/me/settings` as `user_setting('workspace')`; a page load never writes it.

## The three scopes

**Instance**, `/settings`: what the server runs with, data retention, telemetry, the instance's keys, secrets, integrations, users, permissions, and the list of workspaces.

**Workspace**, `/w/<workspace>/settings`: title, description, hours, home repository, projects, the workspace's SSH keys, and a link to the variables that reach it. Projects are added, edited and removed here and nowhere else. The root is not a workspace: it has no `/w/` page and no row. The Workspaces step, `/settings/workspaces`, lists the named workspaces and adds one.

**User**, `/users/<name>/settings`: the workspace the pages open on, the agent and folder a prompt starts from, the sidebar's order and visibility, the user's own SSH keys, and the instance keys granted by role or name. An admin edits another user's page with `user/edit`; the user's own page takes no permission beyond the session.

Where each area lives:

| Area | Scope | Page |
|---|---|---|
| Instance, data retention, telemetry | instance | `/settings/instance`, `/settings/retention`, `/settings/telemetry` |
| Instance keys, instance secrets | instance | `/settings/keys`, `/settings/secrets` |
| Integrations, users, permissions | instance | `/settings/integrations`, `/settings/users`, `/settings/permissions` |
| Workspaces list, add, import | instance | `/settings/workspaces`, `/settings/workspaces/new` |
| Root projects | workspace, the root | `/settings/workspaces#projects`; add and edit under `/settings/workspaces/projects/...` |
| Workspace title, description, hours, recursive, sidebar limit | workspace | `/w/<workspace>/settings` |
| Home repository | workspace | `/w/<workspace>/settings#home` |
| Projects | workspace | `/w/<workspace>/settings#projects`; add and edit under `/w/<workspace>/settings/projects/...` |
| Workspace SSH keys | workspace | `/w/<workspace>/settings#keys`; the root's in `/settings/workspaces#keys` |
| Workspace secrets | workspace | `/w/<workspace>/settings/secrets`; the root's in `/settings/secrets` |
| User defaults, sidebar, SSH keys | user | `/users/<name>/settings` |

## Keys

An SSH key has one scope: `instance`, `workspace:<workspace id>` or `user:<user id>`. Instance keys reach the runs of the roles and users linked to them; a workspace key reaches every run of its workspace; a user key reaches the runs that user starts and no other run. The encryption key is the instance's alone, and it encrypts every secret.

`GET /api/keys` lists the instance's keys; `GET /api/workspaces/{folder}/keys` and `GET /api/users/{id}/keys` list the keys of one workspace or user. A user reads their own keys; another user's take `user/edit`.

## What this pass implements

- [x] Every main sidebar link is unprefixed at the root and under `/w/<workspace>/` in a named workspace, and every internal link is swept to match.
- [x] Old paths answer 404. No redirect stands in for a page that moved.
- [x] A workspace switcher in the header, and the stored default in `user_setting('workspace')`.
- [x] `/users/<name>/settings`: defaults, sidebar order and the user's own keys.
- [x] Instance, workspace and `user:<id>` SSH key scopes, and `ForRun` deciding a run's keys by all three.
- [x] `secret.workspace_id`, written beside the runtime scope, and `/w/<workspace>/settings/secrets`.
- [x] `project.workspace_id`, with projects added and edited only from workspace settings.
- [x] `note.workspace_id` holds workspace IDs; folder names are rewritten by the migration.
- [ ] Per-workspace sidebar order and visibility. The order is one order, keyed by the path without its workspace.
- [ ] Converting existing instance-key grants into `user:` keys. They are listed on the user's page as granted, read only.
- [ ] Thread and comment workspace ownership. The note to thread and comment restructure is the next pass.
- [ ] Filtering the content of inventory, workflows, threads, artifacts and schedules by workspace. This pass puts the navigation where its workspace is and isolates settings, secrets and keys.

## Data

| Change | Table | Migration |
|---|---|---|
| A user's own settings | `user_setting(user_id, name, value, updated_at)` | `modules/settings/schema/user_setting.up.sql` |
| A secret's workspace | `secret.workspace_id`, backfilled from `scope` | `modules/settings/schema/workspace_secret.up.sql` |
| A note's workspace | `note.workspace_id`, folder names rewritten to IDs | `modules/threads/schema/note_workspace.up.sql`, `workspace_note.up.sql` |
| A project's workspace | `project.workspace_id` | `modules/settings/schema/workspace_project.up.sql` |
| A key's scope | `key_info.scope` gains `user:<id>` | no column change |

`user_setting` holds `workspace`, `default_agent` and `default_place`. A value that names a workspace or folder the user may not see is ignored where it is read, not where it is written.
