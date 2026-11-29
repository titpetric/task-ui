# Development

## Screenshots

Every view, in both themes and on a phone, is in [docs/screenshots.md](screenshots.md); the pictures are under `docs/assets/`.

`scripts/demo.sh` regenerates them: it serves a copy of `testdata/demo`, sets the instance up through the API with curl, starts real runs with `scripts/run.sh`, walks every link of every page with `scripts/crawl.sh` and captures each view with headless chromium through `scripts/chromium.sh`, the phone views included. A run opens in its window from a link: `/runs/<id>#run=<id>`; `#start=<folder>/<job>` starts one; `#menu` opens the drawer; `#actions=<n>` opens the **⋯** menu of row n.

Each browser runs in a systemd scope capped at `TASK_UI_CHROMIUM_MEM` (default `1G`) with swap off, and a shot that runs away dies alone. At most `TASK_UI_CHROMIUM_PARALLEL` (default 2) browsers run at once across all callers; without systemd there is no cgroup cap and only the chromium flags bound the browser. `TASK_UI_SHOT_FILTER` takes only the shots whose names match the ERE and replaces only their files under `docs/assets/`.

Under 860px the sidebar is a drawer behind the menu button, with the folders opening into their jobs, and the tables of jobs and runs fold into cards.

## Row actions

A row of a table shows its main action as a button and the rest behind its **⋯** button, the same menu on every page: users, keys, secrets, projects, workspaces, schedules, workflows, runs, notes and prompts, artifacts, a folder's Jobs and Files, and the inventory's hosts.

- **Visible**: the row's main purpose, at most one or two buttons: **Run** on a job or a workflow, **View** or **Attach** on a run, the copy button of a key's public key. Everything else goes in the menu.
- **Items**: an icon and a text label each, never an icon alone. A link navigates; a button does what its data attributes say, as a loose button does: `data-delete`, `data-api` with `data-method` and `data-body`, `data-copy`, `data-download`, `data-confirm`, `data-confirm-ok`, `data-confirm-phrase` and `data-next`, and `data-empty-tree` for the one action that empties the artifact tree.
- **Order**: the primary items first (open, edit, view), the secondary ones (copy, download, move) after a line, the danger group last, in the bad colour: Delete, Remove, Kill. The menu puts every danger item in the last group, wherever the template lists it.
- **Details**: the top of the menu holds what the row's columns leave out, as label and value: a key's fingerprint and dates, a run's ID and start, the version of an artifact.
- **Accessibility**: the button has `aria-haspopup="menu"`, `aria-expanded` and the label "Actions on <name>"; the items have `role="menuitem"`. A click opens the menu, never a hover; Enter, Space or the down arrow open it on the first item, the arrows, Home and End move, Escape closes it and returns the focus to the button. A click outside, a scroll or a pick close it, and one menu is open at a time. On a phone, under 640px, it opens as a sheet at the bottom.

A template draws one with the `menu` template and the functions of the same names:

```
{{ template "menu" (menu (print "Actions on " .Name)
	(detail "Fingerprint" .Fingerprint "mono" "")
	(item "edit" "Edit links" "href" (print "/settings/keys/" .Name))
	(item "copy" "Copy public key" "data-copy" .PublicKey)
	sep
	(and ($.Can "key/delete") (danger "trash" "Remove" "data-delete" (print "/api/keys/" .Name) "data-confirm" "Remove it?" "data-next" "reload"))) }}
```

`item` and `danger` take an icon of the sprite, a label and pairs of an attribute and its value: `href`, `download`, `note`, `disabled` (its value the note) and any `data-*`, `aria-*` or `title`, the values escaped; an unknown attribute fails the render. `detail` takes a label, a value and `title` or `mono`. `sep` ends a group. `(and $cond (item ...))` leaves an item out while the condition is empty, and a menu with nothing in it draws no button. `menuHTML` in `task-ui.js` draws the same for the rows a script adds. The CSS is in `css/menu.css`.

A keys table has the same columns on every page, the Keys page, the Instance page, a workspace's page, Your SSH keys and a user's edit page: Name, as wide as the names, with the encryption key marked, Algorithm, Size in bits, Public key filling the rest, cut with an ellipsis, with a copy button for the whole line, and the **⋯** menu with the fingerprint, the dates, the purpose and the links in its details.

## Lists and actions

[Sitemap](sitemap.md) lists every page with its lists, its head actions, its row actions, its forms and its empty lines. The pages follow one set of rules:

- **Create actions** sit in the page head, top right, for the page's main list: **Add project**, **Add workspace**, **Add user**, **Add variable**, **Add workflow**, each with the plus icon, and **Upload key** and **Generate key** for keys. One button per head is primary. A second list on a page holds its own in its block head, small and plain: a workspace's keys, a user's keys on their edit page.
- **Reach**: an entity's page links the forms that add what it owns, within two clicks of the page: a workspace adds a project, an SSH key and a variable; a user adds a key; a project adds a schedule. Whoever builds a link to one of these pages takes it from `frontend/view/create.go` (`AddProjectHref`, `WorkspaceKeysHref`, `WorkspaceSecretsHref`, `UserKeyHref`), and the folder menu, a row menu, the dashboard's Add menu and an empty line cannot differ. What the user may add anywhere is `Page.CreateItems`, each behind the rule of the page it links. An empty list says what is missing and carries the button that adds it; a count of none is an "add" link for a user who may, never plain text.
- **Roles** are not entities with a page; a role's Permissions block lists its users and its keys, and the role on the Users list links to it.
- **Keyboard**: the page starts with a skip link to `main`; nothing in the header carries `tabindex="-1"`; a field without a visible label has an `aria-label`.
- **Page-level danger**, deleting what the page shows, goes in a **⋯** menu at the end of the page head, never a loose red button: a workspace, a project's checkout, a workflow, a user, every artifact.
- **Words**: "Add <thing>" creates. "Delete" ends a record or data for good: a user, a secret, a schedule, a workflow, a note, an artifact, a key's backup, a workspace with its keys and secrets. "Remove" lets go of what can come back: an SSH key, whose files stay in the key folder; "Remove checkout", which the remote can clone again; a step of a workflow. The confirm button repeats the item's label. A link to a settings page reads "<Kind> settings", Project settings, Workspace settings, and the page's title repeats it, with the folder as a badge.
- **Empty lists**: a list with no rows draws no table. Its block head holds one line, "No keys added.", between the heading and the buttons that add to it, from `blockhead`:

  ```
  {{ template "blockhead" (head "Keys" "SSH keys the workspace's runs get" (and (not .Keys) "No keys added.")
  	(item "upload" "Upload key" "href" "/settings/workspaces/acme/keys/upload")
  	(item "key" "Generate key" "href" "/settings/workspaces/acme/keys/generate")) }}
  {{ with .Keys }}...the table...{{ end }}
  ```

  `head` takes the title, a note, the empty line or a false value, and buttons made with `item`, `primary` or `danger`, a false value left out. A list a filter empties, runs or artifacts, keeps its table and an empty row.
- **Copy**: a value to copy is the `copyable` template, `(list value label [shown [fill]])`: the value in code and the copy button right after it, for a public key, an ssh login, a link or a command; `fill` makes it take the width it has, the value cut with an ellipsis and whole in the tooltip. The same value may also have Copy in the row's menu.
- **One template per entity**: keys list through `keyhead` and `keyrow`, projects through `projecttable`, a user through `user`, a row's menu through `menu`. A page that lists them again uses those.
- **Forms**: a label above each field, its help in faint text beside the label, Cancel and the primary submit at the bottom right in `form-foot`. A page of two or more forms or lists puts each in a block with a heading: a workspace's Settings, Projects and Keys.

## Prose

`task lint:docs`, the atkins job `lint:docs`, reports what vale finds: every markdown file and every template whole, and the comments out of the Go, PHP, JavaScript and CSS. The style is `llm-slop`, thirty-one rules vendored under `.vale/styles`, so it needs no network. `.vale.ini` declares the globs and switches the style off for the two vendored trees, the compiled `templates_c/`, the testdata fixtures and the four generated documents.

**A finding in a template is deleted, never rewritten.** The hint under a field, the paragraph under a heading, the `placeholder` in an input: where vale flags one, the text goes, and the element with it when the text was all it held. None of it was written for a reader: it is filler an agent left behind, and rewriting it only launders the same sentence. A control that needs a name keeps one: cut the flagged words and leave the shortest label that still says what the control does, so `title="Show the answer"` becomes `title="Show"` and the button stays reachable.

A glyph is not language. `…`, `→` and `•` are flagged by `llm-slop.Punctuation`, which asks for the ASCII on a keyboard: a separator or a masked value takes `->`, `...` or `*` and stays where it is. Deleting one is deleting markup.

It is run by name and never from `default` or `lint`. The tree is not at zero, so a job that fails on every run gates nothing; the count comes down on its own schedule.

git decides which files vale reads, `git ls-files --cached --others --exclude-standard`, because `.gitignore` already names the composer `vendor/` trees and the agent worktrees.

## Local instance in Docker

`task docker:manager` builds `docker/Dockerfile.manager` and serves the checkout at https://task.localhost through the machine's caddy. The service declares only `caddy` labels on the `projects-ingress` network, publishes no host port and runs docker in docker for the jobs that call docker.

The checkout is mounted at `/work/titpetric/src/task-ui` and served as the `task-ui` project of the `titpetric` workspace, whose home is a clone of https://github.com/titpetric/task-ui: the workspace page `/f/titpetric` draws its README inline, and its projects are listed beside it. The workspace is found on disk, so no row has to be made for it. The UI lists the repository's own atkins and Taskfile jobs. `@shell` opens in the checkout. `/work/home`, the workspace home, the Go cache and the inner docker's state are named volumes; the data and key folders are the checkout's own `data/` and `keys/`, which are gitignored, so `.htpasswd`, the database and the encryption key stay on the machine and read from outside the container.

The first boot over an empty `data/` seeds `admin`/`admin`. Sign in at https://task.localhost and the setup page asks for the user that replaces it; the new user is an admin, and the default one is removed from `.htpasswd` and from storage.

A `mod_*.php` edit and an edited top-level `.tpl` show on the next request. A component template, a `code/Task` class, a new `@route`, an asset change or a Go change need `task docker:manager:reload`: it precompiles the templates, rebuilds the binary and restarts the server. `task docker:manager:shell` opens a shell in the container and `task docker:manager:down` stops it; `docker compose -f docker/docker-compose.manager.yml down -v` drops the named volumes too, while `data/` and `keys/` stay.

Inside a job, a `docker` bind mount uses `$PWD`. The inner daemon resolves it in the container. `TASK_UI_HOST_PWD` names a path on the machine that the daemon cannot see.

Git reads `/data/gitconfig`, seeded on the first boot as `task-ui dev <dev@localhost>` and overridable with `TASK_UI_GIT_NAME` and `TASK_UI_GIT_EMAIL`. The host's `~/.ssh` is mounted read-only. A commit made in the container uses the same key as the host.

## Layout

Packages are the bounded contexts, one per domain, singular. The dependency runs one way: `app` to everything, `api` and `frontend` to the domains, the domains to `model` and `storage`, `model` to nothing of ours.

A domain with more than one package nests them: `inventory/hostinfo`, `inventory/hostpath` and `inventory/hostrun` answer for the hosts of one inventory, and `voice/stt` reads a clip on this instance. A domain with one package stays at `feature/<name>`, such as `recording`, `note` or `meeting`. Spoken replies are orchestrated by the page's own `theme/assets/voice/` and the `speak` job of `titpetric/stt`, so no Go package answers for TTS.

| Package                   | Holds                                                                                                                                                                                                           |
|---------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `schema`                  | the SQL migrations, the source of truth of the data model (mig)                                                                                                                                                 |
| `model`                   | the mig generated types and the rules on them                                                                                                                                                                   |
| `storage`                 | CRUD per table over pdo, one in-memory database per test                                                                                                                                                        |
| `detector`                | the conventions: a `Detector` per file kind, returning a `Source` of `Target`s                                                                                                                                  |
| `layout`                  | where a folder ID lives on disk and back: `<ws>/home` and `<ws>/src/<project>` under the root, `home` and `src/<project>` for `internal`; the only place that maps IDs to directories, and the layout migration |
| `folder`                  | the catalogue: a `Folder` with its `Job`s, discovery under the root, the project configuration                                                                                                                  |
| `runner`                  | sessions: a `Process` on a pty, the terminal `Frame`, subscribers, artifacts                                                                                                                                    |
| `scheduler`               | cron `Expression`s and the `Loop` that starts due schedules                                                                                                                                                     |
| `hours`                   | the office hours `Rules` the runs of a workspace may start in                                                                                                                                                   |
| `recording`               | the asciicast files                                                                                                                                                                                             |
| `access`                  | who may do what: the password file, `Sessions`, tokens, the `Guard`                                                                                                                                             |
| `secret`                  | the secrets, encrypted at rest with the instance's encryption key through its `Vault`, their scopes and their read log                                                                                          |
| `keystore`                | every key of the instance in one flat folder, what each is for and whose runs get it                                                                                                                            |
| `envfile`                 | the dotenv files of older instances: a workspace bundle carries them, and an import writes them into the folder                                                                                                 |
| `sshkey`, `git`, `dotenv` | the key pairs, the checkouts, the dotenv lines it writes                                                                                                                                                        |
| `permission`              | what a user may do, from `config/permissions.yml` and the policies of the user and the role                                                                                                                     |
| `config`                  | the embedded configuration: `permissions.yml` and `context.md`                                                                                                                                                  |
| `note`                    | the notes board: messages, replies and the notes that hand someone an instruction                                                                                                                               |
| `workflow`                | workflows: named chains of jobs, started one after another as ordinary runs                                                                                                                                     |
| `workspace`               | what a workspace holds beside its checkout: its keys, and its export bundle                                                                                                                                     |
| `agent`                   | the host commands of the Claude built-ins, `task-ui agent note                                                                                                                                                  |
| `claude`                  | Claude Code for task-ui's own uses, such as the summary of a run's output                                                                                                                                       |
| `integration`             | the settings of the services task-ui talks to, encrypted with the instance key                                                                                                                                  |
| `beszel`                  | the client of a Beszel hub, for the host inventory                                                                                                                                                              |
| `forgejo`                 | the client of a Forgejo instance and the sync of its organisations and users into workspaces and projects, with the push hook's signature                                                                       |
| `artifactstore`           | the files runs leave, as one tree with its history in git                                                                                                                                                       |
| `retention`               | the Data retention rules and `task-ui cleanup`, which applies them                                                                                                                                              |
| `channel`                 | `task-ui channel`, the Claude Code channel of the notes that name a user                                                                                                                                        |
| `event`                   | the in-memory bus the pages follow, by topic                                                                                                                                                                    |
| `sshagent`                | an ssh agent on a socket of its own, serving keys from memory to a run                                                                                                                                          |
| `sshprobe`                | who task-ui signs in to a host as over ssh                                                                                                                                                                      |
| `inventory/hostrun`       | the runs of `@host:<host>`, a command on a host of the inventory                                                                                                                                                |
| `inventory/hostinfo`      | a host's filesystems and its containers' sizes over its ssh login, for the expanded row of the inventory                                                                                                        |
| `inventory/hostpath`      | the paths of the container task-ui runs in as its docker host sees them, for a run's `docker run -v`                                                                                                            |
| `voice/stt`               | speech to words on this machine with whisper.cpp, for a dictation and the orb                                                                                                                                   |
| `skills`                  | asks atkins what runs in a directory: its pipeline and the skills that apply                                                                                                                                    |
| `tooling`                 | asks atkins what the tree has been running, every command with its time, the `Report` behind the panel on the runs page                                                                                         |
| `markdown`                | markdown rendered as HTML                                                                                                                                                                                       |
| `highlight`               | the coloured HTML of the files a pipeline reads                                                                                                                                                                 |
| `diskusage`               | how much space a directory takes, files and git history apart                                                                                                                                                   |
| `argv`                    | the arguments a user types for a job, split as a shell splits words                                                                                                                                             |
| `internal/rulelint`       | matches the permission checks of the code against `config/permissions.yml`                                                                                                                                      |
| `phpscript`               | the plugin boundary: the `Task\Module` and `Task::` bindings, discovery of a `modinfo.php`, the runtime pool and the handler that serves `/m/<vendor>/<name>` ([Modules](modules.md))                           |
| `api`                     | the JSON endpoints and the attach socket                                                                                                                                                                        |
| `mcp`                     | the MCP server: JSON-RPC tools that call the API as the token's user                                                                                                                                            |
| `frontend`                | the pages; `frontend/view` renders them from embedded templates and assets                                                                                                                                      |
| `app`                     | the composition root: configuration, wiring, serving                                                                                                                                                            |

A convention is a `Detector` in the `detector` package: one type that reads a folder and returns a `Source`, added to the `Detectors` list. The rest of task-ui runs on sources and jobs and never asks which kind they are.

A module's PHP is held to the pipeline it ships: `phpscript fmt -l` reports what the formatter would rewrite and `phpscript lint` reports undefined names, unreachable code and unused variables. A path of `./...` makes either one recursive and a bare `.` reads the files of one directory; the recursive walk skips a directory named `vendor` or `.git`, and the bare form reads no directory at all. Neither reads a sentence, so vale reads the comments instead.

`splint ./...` (`task lint`) is the bar: every file has a test beside it, every exported symbol a test that reaches it, every symbol a file named for it, and every dependency one import per package. Tests are black box, parallel, and share nothing. `go test ./...` runs the unit tests alone; the tests that run processes, open a database or use the network sit behind the `integration` build tag, see [Testing](testing.md). A test takes under a second, and `scripts/test.sh` is what says so: it runs the packages a change touched and the packages that import them, then fails on anything over the budget. `scripts/test-integration.sh` runs the tagged suite one package at a time and splits a package of more than twenty tests into batches of twenty, because the `frontend` package needs more than the memory cap when its tests run together; it reports the tests over five seconds the same way. Every batch, and every other package, is green before a release. `go run ./internal/cmd/rulelint` (`task lint` too) matches the permission checks against `config/permissions.yml`: every rule a check names is in the file, and every rule the file holds has a check. A check names its rule as a string literal, `h.require(w, r, "secret/edit")` in Go and `{{ if .Can "secret/edit" }}` in a template, where the lint finds it. `config/context.md` tells an agent what task-ui is, area by area, for the MCP instructions and every Claude run; keep it in step with the features. Its test fails when a section or permission of `config/permissions.yml`, an MCP tool or a built-in job has no line there.

---

[Contents](README.md) · [Running the server](running.md) · [API](api.md)
