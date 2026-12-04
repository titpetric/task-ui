# Restructure: workspace, project, thread, comment

This is the decision document for the restructure asked for on 2026-12-03. It records the target model, what leaves the tree, the three settings scopes, the single project entry point, the new thread schema and a flow catalogue with a check per flow. It is a plan, not a description of the code as it stands.

## The model

`workspace -> (project?) -> thread -> comment`, every relationship 1:n.

- A workspace is the top-level unit. The root is the instance's own workspace, stored as `internal` and laid out at the root; it is not a project.
- A project belongs to exactly one workspace. A thread may sit on a workspace alone, before any project exists.
- A thread is the unit. A comment is one row in it. A prompt, a live Claude turn, a chat message, a run discussion and a refinement request are thread kinds, not separate products.
- Runs and artifacts hang off comments and threads. A run is still the execution record.

`note` stops being a concept. Its roots become threads and its replies become comments.

## What leaves the tree

Archived under `../task-ui-archive/`:

- `orbs-stt-tts-voice-meetings/`: `phpfront/app/modules/orb`, `feature/meeting`, `storage/meeting_storage*`, `app/model/meeting*`, `app/api/meeting*`, the orb schemas and permission migration, `docs/guide/orb.md`, the browser orb assets `theme/assets/voice/orbs.js`, `orb.json`, the stage and avatar markup in `components/voice.tpl`. The STT/TTS chain stays: `feature/voice/stt`, `app/api/voice*`, `theme/assets/voice/{voice.js,tap.js,voice.css}`, the dictation components except the orb stage. A prompt enables a recording and its transcript with a button, with no orb drawing.
- `refinement/`: `phpfront/app/modules/refinement` with its schemas, assets, action file and sidebar migration, plus `app/model/sidebar.go`'s Refinement row and the tests that pin it.

The generic dispatcher (`app/dispatcher.go`, `Task::dispatch`, `Host::dispatch`) stays: other modules use it.

## Settings in three scopes

Every setting is user, workspace or service. The table below is the assignment.

| Scope | Settings | Storage after the move | Editor |
|---|---|---|---|
| user | sidebar order and visibility, default agent, default prompt place, voice preferences | new `user_setting(user_id,name,value)` and `user_sidebar(user_id,href,position,hidden)`; fall back to `sidebar` while unset | the user; an admin with `user/edit` |
| workspace | title, description, home repository and branch, hours, shallow, sidebar limit, project allow lists and commands, workspace secrets and keys | `workspace` and `project` rows keyed by ID, secrets `scope=workspace:<id>`, keys `key_info.scope=workspace:<id>` | `workspace/edit`, `project/edit`, `secret/edit`, `key/edit` |
| service | instance ID, backlog length, parent environment, retention rules, telemetry, integrations and their tokens, instance keys, user accounts and permissions | `setting`, environment, `secret scope=all`, `integration:<id>` secrets, key folder | admin, or `integration/edit` and `key/edit` |

Retention, telemetry and the parent environment stay instance-wide. Integrations stay service tokens; a user's Spotify link is already user-scoped.

Migration order: add `user_setting` and `user_sidebar` first, read them with a fallback, then add `project.workspace_id` and backfill it from the folder prefix. Never edit an applied migration; every change is a new file under the owning module's `schema/`.

## Projects: one entry point

The only place a project is added or synced is the workspace settings page, `/w/{folder}/settings`, and `/settings/workspaces` for the root. **Add project** opens the edit form at `/w/{folder}/settings/projects/new`, or `/settings/workspaces/projects/new` at the root. **Sync** runs the workspace's `@forgejo-sync` job.

Remove these duplicate affordances:

- the dashboard **Add** menu entries for project, workspace, user, key, secret and workflow;
- the Projects page head and block buttons;
- the Workspaces row menu **Add project** and the empty-cell add link;
- the workspace edit page head **Add project**;
- the folder page head and menu **Add project**.

Apply one rule everywhere: one primary action per view, listed once where the things are listed, opening an edit form. Repeatable or destructive actions live once in the row menu of the list that owns the thing. Pull now and remove checkout move to the workspace settings project table only. Add workspace stays only on the Workspaces list. Add user stays only on Users. Add secret stays only on Secrets, and a workspace settings page links to the filtered list.

## Threads and comments

New tables under `phpfront/app/modules/threads/schema/`:

```
thread(id PK, workspace_id, project_id DEFAULT '', folder, kind, title, user_id,
       user_name, agent, state, about_run_id, about_workflow_run_id, origin,
       area, fork_of, report_markdown DEFAULT '', deleted_at, created_at, updated_at)
comment(id PK, thread_id, user_id, user_name, body, spoken, audio_path, state,
        run_id, agent, edited_at, created_at)
thread_participant(thread_id, user_id, user_name, last_read_at)
comment_event(id, comment_id, run_id, question_id, seq, kind, tool_id, body, data, created_at)
thread_artifact(thread_id, comment_id, path, kind, created_at)
```

`live_session` and `live_turn` stay keyed by `thread_id`; their question and answer IDs become comment IDs. `run` stays.

Reconciliation: note roots become threads, replies become comments, `note_event` becomes `comment_event`, `note_participant` becomes `thread_participant`, `refinement_thread` and `refinement_comment` become `thread`/`comment` with kind `refinement`. The old tables are dropped in the last phase, after readers and writers move in the same phase.

Identity: `workspace.id` and `project.id` become the keys in the new tables. `folder` remains the checkout path. Moving a project updates `project.folder` and `project.workspace_id`, and nothing else points at the old path, so the current "left behind" warning goes away.

API: `GET/POST /api/workspaces/{id}/threads`, `GET /api/threads?workspace=&project=&kind=&q=`, `GET /api/threads/{id}`, `POST /api/threads/{id}/comments`, `POST /api/threads/{id}/turns`, `GET /api/threads/{id}/events`. `/api/notes` and the old `/api/threads` remain aliases until the MCP tools and the thread JavaScript move.

## User flows and how each is checked

| View | Primary action and result | Check |
|---|---|---|
| Dashboard `/` | open a workspace -> `/w/{folder}`, or its projects -> `/f/{id}` | browser driver follows the first workspace link; screenshot |
| Workspace `/f/{id}` | prompt -> `POST /api/prompts` -> `/w/{workspace}/threads/{id}`, or `/threads/{id}` at the root | Go integration in `app/api/prompt_test.go`; thread page step |
| Project page | prompt -> a thread on this project | same prompt test with a project ID |
| Threads `/threads`, `/w/{workspace}/threads` | new thread -> prompt -> thread page | `app/api/threads_integration_test.go` |
| Thread `/threads/{id}`, `/w/{workspace}/threads/{id}` | reply -> `POST /api/threads/{id}/comments` | API test; SSE event assertion |
| Run `/runs/{id}` | attach/view; prompt about the run | `app/api/run_test.go`, `prompt_test.go` |
| Settings > Retention | save -> `PUT /api/retention` | phpt fixture over `Task\Retention`; Go `saveRetention` |
| Settings > Telemetry | save -> `PUT /api/telemetry` | `app/api/telemetry_test.go` |
| User settings | save sidebar -> `PUT /api/me/sidebar` | `storage/sidebar_storage_integration_test.go`; API test |
| Settings > Integrations | save -> `PUT /api/integrations/{id}` | `integration/store_test.go`; API request test |
| Settings > Secrets | add -> `POST /api/secrets` | `storage/secret_storage_integration_test.go` |
| Settings > Keys | generate -> `POST /api/keys/generate` | `app/api/key_test.go` |
| Settings > Users | add -> `POST /api/users` | `app/api/user_view_test.go`; API test |
| Workspace settings | add project -> form -> `POST /api/projects`; sync -> run | Go integration with a `file://` repository; `integration/forgejo/sync_test.go` |
| Project edit | save/move -> `PUT /api/projects/*` | `app/api/project_move_test.go` |

The rule for new work: every new action gets one phpt fixture or one Go test that follows it to its result. A page with a primary action and no test is an unfinished port.

## Phases

1. **Archive and remove**: move orb, meetings, refinement and the orb dictation UI into `task-ui-archive/`, keep STT/TTS behind a record button, drop the routes, navigation rows, schemas and tests.
2. **Settings foundations**: add `user_setting` and `user_sidebar` with fallback; per-user sidebar.
3. **Workspace ownership**: add and backfill `project.workspace_id`; move project, secret and key pages under workspace settings; one add-project entry point; delete the duplicate actions listed above.
4. **Threads and comments**: add the shadow tables and dual-write; backfill notes and refinement; switch readers, APIs and MCP tools; keep aliases.
5. **Retire and verify**: drop the old tables and routes and run the flow catalogue as the acceptance gate.

## Risks

- SQLite cannot alter the `note.channel` and `note_event.kind` CHECKs. The new tables avoid a rebuild, but the backfill must map every constraint value or abort.
- Retention and PHP readers hardcode `note`, `note_event` and `refinement_*`. Writers and readers move in the same phase, or rows are hidden or deleted.
- Identity is inconsistent today: secrets use `workspace:<folder>`, some key code uses the workspace ID, and migrations wrote folder names. The backfill maps both and aborts on an unmapped row.
- `/api/notes` and the note JSON shape are read by `integration/mcp/note_tools.go` and `threads.js`. Keep aliases and field names until a versioned cutover.
