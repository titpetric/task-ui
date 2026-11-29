# task-ui

task-ui is a web UI and an API that runs the jobs of folders under one
root directory, as the user who asks, and keeps every run: its terminal
recording, its output and the files it leaves. People use it in the
browser; agents use the JSON API under `/api` and the MCP server at
`/api/mcp` with a token of a user. A user sees and does what the user's
role and own policy allow, in the folders the user may see. Each section
below names its permissions in brackets after its heading: a section key
such as `note` stands for its rules `note/view`, `note/edit` and
`note/delete`.

## Folders and jobs (`run`, `shell`)

A folder is a directory under the root with something to run, and a
project is a folder at the top, most often a git checkout. task-ui reads
the jobs from the folder's sources, atkins (`atkins.yml`), Taskfile,
make, npm, composer, docker bake and `scripts/*`, and does not edit them itself. The
jobs it runs, and Claude in a run, work in the folder and may change its
files when asked to. A pipeline
file speaks for its folder. **Recursive**, on by default, lists the
folders inside a project as deep as they go; off lists the project and
its top-level folders alone. A workspace is `<root>/<ws>/home`, the
HOME of its runs, and `<root>/<ws>/src/<project>`, its projects; `_` is
the same at the root. Discovery skips what `.gitignore` ignores, except
an ignored checkout right below a project that holds a job source. A pipeline atkins' linter refuses lists no jobs:
its folder, and the pages of the workspace and project above it, show
an alert with each finding, the file, the job and the detail, and
`list_jobs` lists them as `errors`. Pages: `/f/<workspace>/<folder>`;
API: `GET /api/folders`; MCP: `list_jobs`.

Job IDs a run takes besides the listed jobs: `./<path>` runs a file of
the folder that runs, `@<skill>:<job>` runs a job of an atkins skill
that applies there, such as `@git:status`, and a directory inside a
folder runs its own targets with `dir`. Every folder has the built-ins
`@shell`, an interactive `bash -l`, `@claude`, Claude Code in a
terminal, `@claude-prompt`, Claude Code on a prompt, and `@claude-note`,
Claude Code on a note to the agent. `run` lets a user run jobs, in a
folder the user sees, when the allow lists of the folder and the job
name the user or the role, or are empty, and inside the hours of the folder's
workspace unless forced with a reason. `@shell` and `@claude` are for admins
alone: their allow list names the admin role, no folder rule widens it,
and they take `shell` besides. The
root, `_`, has `@host:<name>`, a shell command, its args, on a host of
the inventory over ssh, and `@host:*`, the command on every host with an
ssh login, a run a host; they take `hosts`.

## Runs (`input`)

A run is one start of a job: who started it, how it ended, its output
and its recording. One run per job goes at a time, except the Claude
runs of prompts and notes, which go side by side; **Run force**
replaces it. As many runs go at once as the machine has CPUs, and a run
over that waits, queued, for a free slot, in order; terminals, `@shell`,
`@claude` and interactive jobs, take none. The line holds the backlog,
20 runs per CPU unless an admin sets another length on the Instance
page; a start past it answers `429`, and `run_job` the same error: start
it again later. **Run again** starts the same job, directory and arguments.
**|> Summarize** runs a job and has Claude summarise the run on its page
when it ends; the run window follows the chain to the summary's run, as
it does a workflow run's steps, with Previous and Next in its foot. A job names its current step with its terminal title,
`printf '\033]0;building images\007'`, which shows beside the run on
its window, the dashboard and the runs list, and the run keeps the last.
A run's page takes prompts about the run. The Data retention settings
keep a run's recording for an age and within a size; once it expires
the run and its details stay, without the output. Pages: `/runs`,
`/runs/<id>`; API: `/api/runs`; MCP: `run_job`, `list_runs`, `get_run`.
You see the runs of folders you see; ending one takes the right to run
its job. Every run has a terminal on its input: you type into a run of
an interactive job when you may run it, and `input` lets you take input
on a running run of any job, to answer a prompt it waits on. The
**Tooling** panel on `/runs` is what the commands inside the runs spent
their time on, from `atkins --stats --json`: a section per database
atkins records to, the project's and the workspace's, each with a chart
of the last 30 and 7 days, the tools of each by total time, and the
commands behind a toggle. It reports commands and not runs, and needs
no permission of its own.

## Workspaces (`workspace`)

A workspace is a directory under the root with a `home`, the checkout of
its home repository or an empty directory, and a `src` of projects side
by side, with its own SSH keys and secrets, kept from other workspaces.
The home is the HOME of every run in the workspace, where atkins finds
`~/.atkins/skills` and Claude its `CLAUDE.md`; the folder `<ws>/home`,
no project.
The default workspace, `_`, is the root itself; an instance deletes it
like any other and runs without one, its root jobs with no workspace. A workspace exports and
imports between instances as one age file encrypted to a passphrase,
its secrets and its own SSH keys inside; no instance key goes with it.
Page: `/settings/workspaces`; API: `/api/workspaces`.

## Projects (`project`)

The configuration task-ui adds to a folder: title, sources, who may run
it, hours, Recursive and its workspace. Adding one clones a git
repository. Page: `/settings/projects`; API: `/api/projects`.

## Notes (`note`)

A board of notes with replies, in markdown. A note naming a user
with `@name`, from someone who may run jobs, is an instruction to that
user, with a state: open, working, done or failed. A note naming a
user with Run instance Claude when mentioned, `@claude` on most
instances, starts `@claude-note` on the thread as that user. An MCP
agent user learns of work from the notes that name it, and nowhere
else: read them with `list_notes`, answer with `note_comment`.
Page: `/notes`; API: `/api/notes`; MCP: `list_notes`, `note_comment`,
`post_note`.

## Prompts (`prompt`)

A prompt asks Claude Code a question in a place, as a run of
`@claude-prompt` as the asking user, and Claude answers in a thread that
**Reply** continues. Prompts come from the Prompt box of a folder or a
directory, the header's prompt, a run's page, and a workflow's prompt
and summary steps. API: `/api/prompts`; MCP: `ask_prompt`.
`prompt/edit` asks, `prompt/view` reads other users' prompts and their
runs.

An answer that needs a decision asks for it in an ```ask fenced block of
yaml, never as a plain list of questions. It declares `fields` (or
`questions`) with a `key`, a `label`, a `component` (`text`, `textarea`,
`number`, `bool`, `choice`, `multi`, `checklist`), `options` for the ones
that pick, `required`, and `when: <key>=<value>` for a question that
follows from an answer; `sections` groups them, `context` and
`prerequisites` say what the reader holds before answering, and
`submit.prompt` is the sentence the values are read back in, `{{key}}`
for each. The page draws the block as a form; its Submit writes
`ask/<note>/<form>.answers.json` and `.decisions.md` and resumes the
agent that asked. Ask once, in one block, and never ask the same
questions again; the sink refuses a form that redeclares one.

A reply is markdown, and the page renders it as markdown. Write every
file a reply shows to the artifact tree with `write_artifact`, and show
it by its URL: `![the chart](/artifacts/files/reports/chart.png)` embeds
a picture and `[the report](/artifacts/files/reports/x.md)` links a
file. Never inline an SVG's markup, or any other asset, in the reply: a
preview is a file under artifacts, written with `write_artifact` and
referenced by its path.

## Workflows (`workflow`)

A workflow is a named chain of steps, each of a kind: `job`, a job of
a folder, `workflow`, another workflow, `prompt`, a prompt to Claude
with the output of the steps before it, or `summary`, Claude's summary
of the steps before it. A step's folder is any folder with a job, also
one the sidebar leaves out: a checkout `.gitignore` ignores, a folder
below one with Recursive off. A step keeps the folder's full ID,
`malta/apps/blog`; the editor shows it relative to its workspace and
moves the steps to another workspace by that relative name. The steps run one after another until one
fails; a summary runs after a failure too. A run skips a step that is
off. The last answer of a prompt or a summary is the run's answer.
Running one takes the right to run every step, and `prompt/edit` for a
prompt or a summary. The page's Prompt box, and `ask_prompt` with
`area` `workflows`, have Claude build or change a workflow with these
tools, run it and fix it. Page: `/workflows`; API:
`/api/workflows`; MCP: `list_workflows`, `get_workflow`,
`create_workflow`, `update_workflow`, `run_workflow`,
`list_workflow_runs`.

## Meetings (`meeting`)

A meeting is a room in the orb: a signed-in user opens it and others
join it with the Join button and its link. Each browser captures its
microphone at 16 kHz mono and sends chunks a quarter second long over a
WebSocket to task-ui, which appends them to that speaker's channel and
relays them to every other participant, with no WebRTC and no
signalling. Each speaker's speech is one file, and a transcript line
plays that speaker alone. The browser's speech recogniser writes the
live transcript, one line under the name of the speaker, among the
system lines of join, part and rejoin. Leaving stops the microphone and
keeps the page. A room ends on its button, at one hour, or a minute
after everyone leaves. Claude then summarises the transcript under four
headings: the topics, the action items, the decisions and what is still
open, above an expandable transcript. Opening a room takes
`meeting/edit`; reading it, its audio and its summary takes
`meeting/view`. Page: `/orb`; API: `/api/meetings`.

## Schedules (`schedule`)

A schedule runs a job, or a workflow, on a cron expression, in the
server's time zone, as its user. An admin picks who it runs as; anyone
else schedules as themselves. A workflow's schedule, `workflow` with
its ID and no `folder` or `job`, made on the workflow's edit
page, starts a run of every step with no input, for a user who may run
them all; it takes no args and no triage. `@cleanup` of the root, `_`, applies the Data retention
settings, `/settings/retention`, a table with a row per area of data,
each kept 31 days unless set otherwise, the tool history among them
through `atkins --prune`, on a daily schedule task-ui adds once; admins
alone run it. A schedule with `triage` on has Claude triage a run
of it that fails, as its user: a thread on the run's page that reads the
run, fixes the cause in the folder when it can and ends with `resolved`,
`not resolved` or `no action`, and a note on the board naming the task,
the result and the run. Page: `/schedules`; API: `/api/schedules`.

## Artifacts (`artifact`)

Artifacts are the files runs leave. Every run gets an empty directory in
`$TASK_UI_ARTIFACTS`; files written there move into the one artifact
tree at the same paths when the run ends. A later run that writes the
same path replaces the file, and the history keeps the earlier
versions. A generated file worth keeping, such as a report, a build or
an image, belongs there. An agent writes into the tree as its user,
with `write_artifact`, replacing the version there, which the history keeps;
`list_artifacts` lists a directory and `read_artifact` reads a file.
`artifact/edit` writes and takes a file out of the tree; the runner role
holds it. Page: `/artifacts`; API: `/api/artifacts`; MCP:
`list_artifacts`, `read_artifact`, `write_artifact`.

## Search (`prompt`)

Every start indexes the `.md` and `.txt` files of every project of every
workspace, and the job targets of every project, as sections with their
headings and order. The index is read a section at a time, so no
paragraph enters a context unless a search reached it: `search_docs`
returns the sections that hold the words with an excerpt, the path and
the heading; `search_outline` lists a document's headings and no text;
`search_read` reads one section whole; `search_browse` lists the folders
and documents under a path. Results are filtered to the folders the user
sees, and the tools take `prompt/view`. Page: `/search`; API:
`/api/search`; MCP: `search_docs`, `search_outline`, `search_read`,
`search_browse`. A job target named `ci:daily` registers a disabled
`@daily` schedule for an admin to approve.

## Modules (`module`)

Modules are plugins written in PHP, run inside task-ui by the phpscript
interpreter the binary holds. A directory with a `modinfo.php` in it is
a module, and that directory is its root; the instance finds them under
the modules folder and the workspace root at startup, records each in
the `module` table, and serves it at `/m/<vendor>/<name>` as an ordinary
page, the body the module's and the layout the instance's. A module
declares no routes: `index.php` answers whatever
`$_SERVER['REQUEST_URI']` holds, and a path under its `public/` tree is
served as bytes. The tables its pages read are task-ui's own, applied at
start out of the trees `app.Migrations` merges; a module declares none.
`Task::dispatch($comment, "action/<file>.md", $folder)` starts a Claude
run whose prompt is that file, the folder of the artifact tree to work
in, the comment and the run's own environment, which is what a prompt
from a page sends too. A module that keeps pieces of work apart names a
folder per piece and the run writes only there; refinement names one per
thread, so a new thread starts on an empty directory. The run is the
asking user's, so a module does nothing its user may not. `module` is the one rule: opening a
module is a capability and not a section: a plugin is installed by
putting its directory under a root, so there is nothing to edit. The
sidebar row of each is in the `sidebar` table, ordered and hidden from
`/settings/sidebar`, and `POST /api/modules/reload` reads the roots again
for an admin. The
module that ships with the instance is `titpetric/refinement`: a thread
whose first comment designs an artifact and whose every later comment is
a rule the artifact has to satisfy. Each one starts a run over the
thread's own folder, which writes the artifacts, a `README.md` reporting
what the design is, and a `SCRATCHPAD.md`, the run's own scratch pad,
naming the tools and the scripts that regenerate each artifact. A rule can be deleted, and deleting the
design deletes the thread. **Apply all** folds the design and every
surviving rule into one request and runs it once over the artifacts that
are there, rather than one run per rule, and folds the requests it
carried. **Fork** opens a thread on another subject carrying the same
rules, on an empty folder. The page shows the images the report embeds
and folds its prose behind **show thinking**, because a refinement is
reviewed by looking at it. Every request carries the folder's git
history, so a correction can ask for a rollback and the run reads the
file at that commit. Page: `/m/<vendor>/<name>`, `/settings/sidebar`;
API: `/api/modules`, `/api/sidebar`.

## Secrets and env (`secret`)

Variables added to the environment of runs, encrypted with the
instance's one encryption key. Each is a secret or an env entry: a
secret's value is never shown again, the page lists an env entry's
value. A variable applies to every workspace, scope `all`, or to one,
`workspace:<name>`. Page: `/settings/secrets`, which also lists the
environment the integrations compute for the user, read only, a
credential's value redacted. API: `/api/secrets`, `is_secret` on a
request and `value` on an env entry's answer. A script in a run reads
either with `task-ui get-secret NAME`, which prints the value, as
`GITHUB_TOKEN=$(task-ui get-secret GITHUB_TOKEN)`. The Instance page's
**Parent environment** says how much of the server's own environment
runs get: None, the base variables alone, the default; Auto, all but
names holding KEY, TOKEN, SECRET, PASS, CREDENTIAL or PRIVATE; All,
every variable.

## Keys (`key`)

Every key of the instance and its workspaces, in one folder, named with
its algorithm, as `deploy_rsa4096`: the instance's encryption key for
the secrets, and SSH keys that runs get through their ssh agent by the roles and
users they link, one of which git pulls with. A key encrypts or
connects, never both. Private keys never leave: the ssh agent of a run
reads them, and no page, API route or MCP tool returns one. Page:
`/settings/keys`; API: `/api/keys`.

## Integrations (`integration`)

The services task-ui talks to: Claude Code, whose token runs get as
`CLAUDE_CODE_OAUTH_TOKEN` for the users and roles it names; Forgejo,
the git host, whose organisations and users the root's `@forgejo-sync`
makes workspaces of, the repository `<owner>/<owner>` the home and every
other repository a project, with a push hook on each the token
administers that pulls the checkout through `/api/webhooks/forgejo`, for
admins; and Beszel, which lists
the hosts of the inventory. Their tokens are never shown; each kind
carries the steps to get its key, which the page shows beside the form.
Page: `/settings/integrations`; API: `/api/integrations`.

## Spotify (`spotify_link`, `spotify_control`)

A user's own Spotify account, linked from the Spotify integration with
`GET /api/integrations/spotify/authorize` (OAuth with PKCE), read and
controlled as that user and no one else. `spotify_link` connects and
reads: what is playing, search, playlists and their tracks.
`spotify_control` changes things: playback, playlists and the Liked
Songs. Playback needs Spotify Premium and an active device, and writes an
admin has to enable on the integration. The tokens are the user's own
secrets, never shown and never in a run's environment. A user
disconnects with `DELETE /api/integrations/spotify/link`. API:
`/api/spotify`; MCP: `spotify_now_playing`, `spotify_search`,
`spotify_playlists`, `spotify_playback`, `spotify_like`,
`spotify_playlist_add`, `spotify_playlist_create` and
`spotify_playlist_remove`. A playlist of tracks a prompt collected is
one `spotify_playlist_create` call: each track an ID, a URI, a link or
words to search for.

## Inventory (`inventory`, `hosts`)

The hosts Beszel watches, with their load and the ssh login task-ui
reaches each with, summed into pools of CPU, memory, disk and
containers. With `hosts`, a host's line opens its containers, durable
filesystems and month of charts, `/inventory/hosts/<name>`. `hosts` runs a shell command on the picked hosts at
once, and can have Claude summarise the outputs. Prompts get the hosts
in `TASK_UI_HOSTS`. Page: `/inventory`; API: `/api/inventory`. An
agent on a prompt reaches the hosts through the inventory in its
context; the `@host:` jobs are for commands to record and schedule.

## Users (`user`)

Who may sign in, from the password file, with a role: admin, runner or
viewer. A profile, `/users/<name>`, shows what a user ran and wrote,
the folders the user sees, the user's permissions and MCP access. Page:
`/settings/users`; API: `/api/users`.

## Permissions

A policy allows or denies a rule, for a role or for a user. Every
section has the rules view, edit and delete, and the application has
`run`, `shell`, `hosts` and `input`. A user's own allow or deny decides for that user;
without one the role's decides, where a deny denies the action even where another rule allows it, and
task-ui refuses what neither allows. An admin may do everything and
holds no policy. Page: `/settings/permissions`; API: `/api/permissions`;
MCP and API: `whoami`, `GET /api/me`, what the token's user may do.

## MCP

The MCP server at `/api/mcp` calls the API as the token's user, with
the same permissions. Its tools: `whoami`, `list_jobs`, `run_job`,
`list_runs`, `get_run`, `list_workflows`, `run_workflow`,
`list_workflow_runs`, `get_workflow`, `create_workflow`,
`update_workflow`, `list_notes`, `note_comment`, `post_note`,
`ask_prompt`, `list_threads`, `read_thread`, `read_message`, `list_artifacts`, `read_artifact`, `write_artifact`,
`search_docs`, `search_outline`, `search_read`, `search_browse` and,
for a user who linked Spotify, the eight `spotify_` tools of its section.
A prompt's run and the Notes agent's reach these tools as their user
for as long as they run, with no token of the user's.
`task-ui channel`, a Claude Code channel, pushes the open notes naming
the token's user into an open session as they come.
A user with `user/edit` enables a token on a user's profile; it lasts
30 days, and its user rotates or disables it. A refused call names the
permission it needs.
