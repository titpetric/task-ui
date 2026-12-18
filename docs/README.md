# Using task-ui

task-ui runs what your source trees declare, and lets everyone watch it run. This guide walks through the screen the way the sidebar lists it: the whole first, then one chapter per section, top to bottom.

![The dashboard, with the sidebar on the left](https://cdn.si/titpetric/task-ui/docs/assets/dashboard-dark.png)

## The screen

The page has three parts.

- **The header.** The TaskUI logo goes to the instance root, `/`, out of any workspace. Beside it, the workspace picker names the selected workspace and links its name to that workspace's dashboard, `/w/<workspace>`; the arrow beside the name opens the list of workspaces to switch to. On the instance pages that name no workspace the picker shows the workspace count instead of a workspace link, and the arrow still opens the switch. Your initials, on the right, open the user menu: who you are, your role, **Profile**, with your activity, folders, permissions and MCP access, **Your settings** for your defaults, sidebar and SSH keys, **Instance settings** with the view permission of any of its sections, and **Logout**. On a phone a menu button on the left opens the sidebar as a drawer.
- **The sidebar.** Everything you can open, in a fixed order:
  1. the views of the page's scope: **Dashboard**, **Inventory** and **Runs** everywhere, plus **Workflows** (with the workflows listed under it), **Threads**, **Artifacts** and **Scheduled** on a page of a workspace, with the selected workspace's own views and workflows kept in the sidebar, then a row per [module](guide/modules.md) the instance found. The index lists none of the four in its menu, which are a workspace's own. [Your settings, Sidebar](guide/settings.md#sidebar) orders the menu and hides a row of it;
  2. the **projects**, each with its jobs and the folders inside it, as a tree: first those at the root, the instance scope `internal`, then each named **workspace**, in its order, with the projects cloned inside it folded under its own row.
- **Recents**, on a wide screen, a rail on the right: the latest runs and workflow runs by anyone. A narrower screen leaves it out; **Runs** lists the same runs.
- **The page.** What you opened in the sidebar. A run you start or attach to opens in a **window** over the page: a terminal on the run, which you close without ending the run.

Three ideas carry the rest of the guide.

- **A job** is a target a folder declares: an atkins or Taskfile job, a Makefile target, a package script, a file under `scripts/`. task-ui reads the files and lists what they declare; task-ui itself never edits them, though a job or a Claude run may change files when asked.
- **A run** is a job running on the server, on a terminal of its own. It belongs to no window: anyone allowed attaches to it, and it goes on when you close every window. One job runs once at a time across the instance; different jobs run side by side, and so do the prompts to Claude, as many at once as the machine has CPUs, the rest waiting queued in order. A terminal takes no turn.
- **A role** decides what you can do, with each user's own policy on top. Viewers watch and read history, runners start the jobs the allow lists let them, and admins may do everything; what each role may do is in [Settings, Permissions](guide/settings.md#permissions).

Every list marks a job, a workflow or a run with `#!`: faint until it has run, then in the colour of how it last ended, green for ok and red for failed or killed, and pulsing amber while it runs.

## Chapters

| Chapter                                | The sidebar section                      | What it covers                                                                                                              |
|----------------------------------------|------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------|
| [Dashboard](guide/dashboard.md)        | Dashboard                                | The terminals running now                                                                                                   |
| [Inventory](guide/inventory.md)        | Inventory                                | The hosts Beszel monitors, and commands run on them at once                                                                 |
| [Workflows](guide/workflows.md)        | Workflows, and the list under it         | Chains of jobs, run with one button                                                                                         |
| [Runs](guide/runs.md)                  | Runs                                     | The run window, the history, a run's page and its output                                                                    |
| [Artifacts](guide/artifacts.md)        | Artifacts                                | Files the runs leave behind                                                                                                 |
| [Scheduled](guide/scheduled.md)        | Scheduled                                | Jobs on a cron expression                                                                                                   |
| [Notes](guide/notes.md)                | The board of a workspace's threads      | Messages, replies, and instructions to the agent                                                                            |
| [Threads](guide/threads.md)            | Threads                                  | Prompts as conversations, the agent picker, and Claude's work rendered live                                                 |
| [Search](guide/search.md)              | The index and its four tools             | The index of documentation and job targets, the API and MCP tools that read it, and `ci:daily` schedules                   |
| [Modules](guide/modules.md)            | A module's row                           | The plugins written in PHP                                                                                                  |
| [Projects and jobs](guide/projects.md) | The tree of projects, folders, jobs      | Folders, the conventions, the git line, skills, Enter Shell, the prompt, a job's page, moving a project, pulls, keys, hours |
| [Workspaces](guide/workspaces.md)      | A workspace's row, its projects under it | Shared tooling, skills, cloning into one, keys, secrets, export and import, what it keeps apart, the prompt                 |
| [Agent data](guide/agent-data.md)      | A workspace's `agent-data/`              | The context repository, HOME, prompt files, memory, the ask index, state and logs, the wiki, isolation                      |
| [Prompts](guide/prompts.md)            | A prompt file                           | AGENTS.md, context.md, TOOLS.md, the render order, the user's system prompt and git identity                                |
| [Recents](guide/recents.md)            | Recents                                  | The latest runs, by anyone                                                                                                  |
| [Settings](guide/settings.md)          | The user menu, Instance Settings         | The instance's steps, workspaces, users, secrets and env, SSH keys, integrations                                             |
| [Harnesses](guide/harnesses.md)        | An agent user's profile                  | The harness, endpoint, key and system prompt an agent user runs with, and the default agent                                  |
| [Dictation](guide/voice.md)            | The microphone in a prompt box           | Recording a prompt, the transcript, the kept clip and the reading of a reply                                                |
| [Asks](guide/forms.md)                 | An ask block of a note's reply           | The yaml dialect: questions, sections, components, options, when, the sink and the artifacts it writes                      |
| [MCP](guide/mcp.md)                    |                                          | Tokens, and the tools an agent runs jobs with                                                                               |
| [Screenshots](screenshots.md)          |                                          | Every view, in both themes and on a phone                                                                                   |

Beside the guide:

- [Settings and workspaces](settings.md): the three scopes of a setting, the routes, the key scopes, and what each pass implements;
- [Running the server](running.md): the Docker image, the environment variables, the password file and the server commands;
- [API](api.md): the JSON endpoints and the MCP server;
- [Security](security.md): the threat model, identity and roles, keys, secrets, terminals and agents, with the findings of a review;
- [Development](development.md): the packages, the lint and test bar, and the screenshots;
- [The front end's shared markup](framework.md): the behaviour a page gets by writing an attribute, the run status label among it;
- [The front end](phpfront.md): the pages being replaced by a phpscript application, its theme, its modules and the task-ui data model as PHP;
- [Modules](modules.md): writing a plugin in PHP, the bindings and what the runtime refuses;
- [Corrections](todo-correction.md): where phpscript and MiniTPL lack what the module system and the ported front end need;
- [Sitemap](sitemap.md): every page, its lists, actions, forms and empty lines;
- [Testing](testing.md): the unit tests of the default run, the integration tests behind a build tag, and a module's PHP under `phpscript test`.
