# Forms and components review

Review of the PHP front end's forms and reusable components under
`phpfront/app`. It inventories the forms and the theme and module component
templates, records the practices now in force, and lists the concrete reuse
work and stale docs.

## Practice rules to enforce

- Reusable components replace duplicated markup and every page uses them:
  `RolePicker` + `role-picker.tpl`, `key-head`/`key-row`/`key-table`,
  `copyable`, `editor`, `who-field`, `recursive-field`, `menu`,
  `block-head`, `ws-key-dialogs` and the other shared components.
- Role selection is one `Task\RolePicker` select in both user add and user
  edit forms, offering admin, runner and viewer in one control. There is no
  separate admin checkbox.
- Query notices and errors come only from the `Task\Notice::notice()` and
  `Task\Notice::error()` allowlists. Arbitrary query text is never displayed
  or passed into a redirect. A dynamic message becomes a predefined entry in
  `Task\Notice`.
- User edit (`/users/<name>/edit`) is a two-column 50/50 layout. The left
  column holds Role and Flags, including MCP agent user, with one shared
  Cancel and Save for role, flags and agent. The right column holds Agent
  (compact harness/model row and system prompt), then SSH keys (personal and
  system) and MCP access. There is no Folders block and no duplicate
  Permissions block. MCP token creation is a smaller nested form in MCP
  access.
- Key tables share `key-head`, `key-row` and `key-table` on every page. The
  table text shows the SHA256 fingerprint (`key fingerprint`); the copy button
  copies the full public key.
- Form-foot buttons are left-aligned, not bottom-right. Nested and dialog
  forms use smaller `btn-sm` buttons. A grouping has one shared Cancel and
  Save, not duplicate button rows.
- The header workspace picker sends the logo to the instance root, links the
  workspace name to its dashboard, and opens the switch list from the arrow.
  The header askbar search input is gone. Workspace views and workflows stay in
  the sidebar through `sidebar-workspace-views.tpl`.
- Headers and doc comments are concise, ASCII and one line. Every component
  has a sibling `.md` describing its scope and fields. (`docs/phpfront.md`
  line 299.)

## Bugs and high-priority findings

- **Fixed in this pass** `phpfront/app/modules/settings/templates/instance.tpl:114` and
  `:116`: the placeholder Encryption key and Git key rows drew a `key` cell,
  a `colspan="4"` cell and an `actions` cell, six cells under the five-column
  `key-head`. Changed to `colspan="3"`.
- **Alignment** `phpfront/app/theme/assets/css/sidebar-settings.css:90` sets
  `.sidebar-form .form-foot` to `justify-content: flex-end`, and
  `matrix.css:57` uses `space-between`; `note.css:24` uses `space-between`
  for `.form-foot.note`. These contradict the left-aligned `form-foot` rule
  in `forms.css:258`. A shared form-foot component or CSS fix should remove
  the overrides and the legacy `span` wrappers.
- **Dialog button size** `workspaces.tpl:42-43`,
  `workspace_settings.tpl:52-53` and `:96-97`, and `confirm.tpl:7-8` and
  `:16-17` use full-size `btn` inside dialogs while `ws-key-foot.tpl` uses
  `btn-sm`. Nested and dialog forms need the smaller buttons.
- **Dead stale scope** `phpfront/app/modules/user/mod_user_edit.php` still
  returns `roles.next`, `agent.api`, `agent.next`, `agent.model_id`, and
  `mcp.user_api`, `mcp.next`, `mcp.edits`, `mcp.enable`; the template no
  longer reads them. `Task\Notice` holds unused `Folders saved`,
  `Workspace imported`, `Workspace moved` and the old separate `Roles saved`
  and `Agent saved` flow values.

## Forms

| Path | Purpose | Current issues | Reuse/update action |
|------|---------|----------------|---------------------|
| `phpfront/app/theme/templates/components/composer.tpl` | Prompt/thread composer, posts via `data-send` | Uses `composer-foot`, not `form-foot`; no shared control row | Keep; consider a shared form-foot variant for the send row |
| `phpfront/app/theme/templates/components/confirm.tpl` | Workflow input dialog and confirm dialog | Dialog buttons use full `btn`; confirm dialog has no form element | Use a shared form-foot component with `btn-sm` in dialogs |
| `phpfront/app/theme/templates/components/conversation-head.tpl` | Thread agent picker | Inline `agent-pick` form, JS-owned | Keep; document JS contract if touched |
| `phpfront/app/theme/templates/components/header.tpl` | Logout form | Plain form/button, no shared button style | Low priority; auth chrome |
| `phpfront/app/theme/templates/components/markdown_ask.tpl` | Ask form rendered from a note fence | `.md` added in this pass; form-foot has no Cancel | Keep dynamic fields single source with `Task\Form` |
| `phpfront/app/theme/templates/components/matrix.tpl` | Permissions matrix save form | `matrix.css` puts the foot space-between, not left | Use shared form-foot; fix CSS |
| `phpfront/app/theme/templates/components/sched-table.tpl` | Schedule rows and inline runs-as picker | Inline `run-as` form; duplicated in schedules index and workflow edit; no shared run-as cell | Extract a run-as cell/field component |
| `phpfront/app/theme/templates/components/ws-key-generate.tpl` | Generate-key dialog form | Duplicates `key_generate.tpl` fields; `.md` documents a non-existent `folder` field | Extract key fields; correct docs to `target`/`prefix` |
| `phpfront/app/theme/templates/components/ws-key-upload.tpl` | Upload-key dialog form | Duplicates `key_upload.tpl` fields; `.md` documents `folder`/`dir` that the template does not read | Extract key upload fields; correct docs |
| `phpfront/app/modules/artifacts/templates/index.tpl` | History filters | Repeated filter markup; no shared filter component | Candidate filter component with runs/workflows/threads |
| `phpfront/app/modules/ask/templates/ask.tpl` | Ask query and index build forms | Legacy `<span></span><span class="actions">` form-foot wrapper; build forms use plain buttons | Use form-foot component; keep no Cancel |
| `phpfront/app/modules/ask/templates/ask_results.tpl` | HTMX result fragment | Partial template with no `.md`; styles live as `.askbar-*` after askbar component removal | Document as module partial or fold into ask component; keep tests |
| `phpfront/app/modules/inventory/templates/host_new.tpl` | Add host via module POST | Legacy form-foot wrapper; no Cancel | Use form-foot component |
| `phpfront/app/modules/inventory/templates/index.tpl` | Run-on-hosts and remove-host forms | Legacy `form-foot note` wrapper does not align left; inline delete form | Use form-foot component; document note variant |
| `phpfront/app/modules/runs/templates/view.tpl` | Run filters with htmx | Repeated filter markup | Candidate filter component |
| `phpfront/app/modules/schedules/templates/_edit.tpl` | Add/edit schedule shared form | Good reuse of `sched-builder`, `run-as-field`, `host-jobs`; full-size page form | Keep; reuse form-foot component |
| `phpfront/app/modules/schedules/templates/index.tpl` | Schedule list inline runs-as edit | Duplicates run-as form from `sched-table.tpl` and workflow edit; notice says `Schedules saved` while workflow edit says `Schedule saved` | Use shared run-as cell; unify notice |
| `phpfront/app/modules/settings/templates/components/integration-card.tpl` | Integration settings form | Page form buttons full size (not dialog); uses shared fields | Keep; use shared form-foot |
| `phpfront/app/modules/settings/templates/harness_form.tpl` | Add/edit harness | Duplicated Cancel/submit markup only | Use form-foot component |
| `phpfront/app/modules/settings/templates/instance.tpl` | Backlog, parent env, tool checks, encryption key rotate forms | Key placeholder row has wrong `colspan`; several inline forms correctly use `btn-sm` | Fix placeholder row; use shared inline form/foot helper |
| `phpfront/app/modules/settings/templates/key_edit.tpl` | Key links form | Good reuse of `key-policies`; duplicated foot markup | Use form-foot component |
| `phpfront/app/modules/settings/templates/key_generate.tpl` | Add instance key | Duplicates `ws-key-generate.tpl` fields; uses `key-name`, `key-purpose`, `key-policies` | Extract shared key form fields |
| `phpfront/app/modules/settings/templates/key_upload.tpl` | Upload instance key | Duplicates `ws-key-upload.tpl` fields; uses `key-name`, `key-purpose`, `key-policies` | Extract shared key upload fields |
| `phpfront/app/modules/settings/templates/model_resource_form.tpl` | Add/edit model resource | Duplicated foot markup | Use form-foot component |
| `phpfront/app/modules/settings/templates/project_new.tpl` | Add project | Duplicated foot markup | Use form-foot component |
| `phpfront/app/modules/settings/templates/project_edit.tpl` | Edit project | Good reuse of `who-field` and `recursive-field` | Use form-foot component |
| `phpfront/app/modules/settings/templates/retention.tpl` | Data retention rules | Save-only foot; no Cancel | Use form-foot component |
| `phpfront/app/modules/settings/templates/secret_form.tpl` | Add/edit variable | Duplicated foot markup | Use form-foot component |
| `phpfront/app/modules/settings/templates/telemetry.tpl` | Telemetry settings | Switch markup repeated four times | Extract switch component; use form-foot component |
| `phpfront/app/modules/settings/templates/user_form.tpl` | Add user | Correctly uses `role-picker`; duplicated foot markup | Use form-foot component |
| `phpfront/app/modules/settings/templates/workspace_new.tpl` | Add workspace | Good reuse of `recursive-field` | Use form-foot component |
| `phpfront/app/modules/settings/templates/workspace_settings.tpl` | Workspace settings, home clone dialog, export dialog | Home/export dialog buttons use full `btn`; duplicated foot markup | Use form-foot component with `small` in dialogs |
| `phpfront/app/modules/settings/templates/workspaces.tpl` | Import workspace dialog | Import dialog buttons use full `btn`; duplicated dialog foot | Use form-foot component with `small` |
| `phpfront/app/modules/threads/templates/index.tpl` | Thread filters and composer | Composer is shared; filter markup separate | Candidate filter component |
| `phpfront/app/modules/user/templates/components/mcp-access.tpl` | MCP tokens block and New token nested form | Nested form correctly uses `btn-sm`; three copyable spans duplicate `copyable.tpl`; `.md` lists dead fields | Use/extend `copyable` for `data-fill` or a fill variant; fix `.md` |
| `phpfront/app/modules/user/templates/login.tpl` | Sign in | Plain POST form; auth-specific styling | Keep; no form-foot needed |
| `phpfront/app/modules/user/templates/setup.tpl` | First admin setup | Plain POST form; auth-specific styling | Keep; no form-foot needed |
| `phpfront/app/modules/user/templates/user_edit.tpl` | Role, flags and agent form; keys and MCP | Matches two-column and shared Save/Cancel practice; key block markup duplicated in `user_settings` and differs from `user-keys` | Share user SSH key block component; remove dead PHP scope fields |
| `phpfront/app/modules/user/templates/user_settings.tpl` | Defaults form, sidebar form, key tables | Sidebar foot CSS right-aligns Save; no Cancel despite old guide text; default and sidebar forms have no Cancel | Use form-foot component; share user SSH key block; fix CSS/doc |
| `phpfront/app/modules/workflows/templates/components/stepeditor.tpl` | Workflow add/edit form | Uses `wfstep` components; full-size page form | Use form-foot component; keep fields |
| `phpfront/app/modules/workflows/templates/components/wfstep.tpl` | Step fields inside the workflow form | Fields have labels via spans/aria-label; no `<form>` of its own | Keep; document contract |
| `phpfront/app/modules/workflows/templates/workflow_edit.tpl` | Workflow edit plus schedule rows | Duplicates schedule table and run-as form from `sched-table.tpl`; notice text differs | Use shared schedule/run-as component |
| `phpfront/app/modules/workflows/templates/workflow.tpl` | Workflow run list filters | Repeated filter markup | Candidate filter component |

## Components

Theme components (`phpfront/app/theme/templates/components/`):

| Path | Input scope | Used by | Issues/action |
|------|-------------|---------|---------------|
| `alerts.tpl` | `data` (`notice`, `error`) | `theme/templates/index.tpl` | Clean; notices are allowlisted in `Task\Notice` |
| `avatar.tpl` | `data_avatar` | users, schedules, workflows, user, recents, sched-table | Clean |
| `block-head.tpl` | `data_block` | Most list pages, user edit/settings, user-keys | Clean |
| `buttons.tpl` | `data_buttons` | profile, page-head, block-head | Clean; forms still hand-build button rows instead of a shared foot |
| `chart.tpl` | `data_chart` | runs, folder, job, workflow | Clean |
| `composer.tpl` | `data_composer` | ask, threads, prompt | Clean |
| `confirm.tpl` | none | `index.tpl` | Dialog buttons full `btn`; use `btn-sm`/shared foot |
| `control-job.tpl` | `data_cc` | control-table | Clean |
| `control-table.tpl` | `data_control` | folder | Clean |
| `conversation-head.tpl` | `data_head` | threads pane | Clean |
| `copyable.tpl` | `data_copy` | key-row, users, inventory | Extend for `data-fill`/placeholder use; MCP block duplicates its markup |
| `crumbs.tpl` | `data` | index | Clean |
| `dialog.tpl` | none | index | Dialog action buttons mix `btn` and `btn-sm`; standardize |
| `editor.tpl` | `data_markdown` | ask, user edit, threads, composer, prompt, note | Clean |
| `empty.tpl` | `data_empty` | threads index | Clean |
| `file-table.tpl` | `data_files` | prompts, folder | Clean |
| `fold.tpl` | `data_fold` | runs view | Clean |
| `folder-pick.tpl` | `data_pick` | No live include; only `Task\Folders::choices()` comment | Orphan from removed user Folders UI; remove or repurpose; `.md` is stale |
| `git-line.tpl` | `data_git` | folder | Clean |
| `head.tpl` | `data` | index shell | Clean |
| `header-workspace-picker.tpl` | `data` workspacePicker | header | Clean; matches root/dashboard/switch-list practice |
| `header.tpl` | `data` chrome | index shell | Clean; logo to root, no askbar search input |
| `host-jobs.tpl` | `data_hostjobs` | schedules/_edit, wfstep | Clean |
| `hours.tpl` | `data_hours` | folder, job | Clean |
| `key-head.tpl` | none | key-table, instance | `.md` says Public key; template says SHA256 fingerprint. Update doc; instance placeholder row colspan bug |
| `key-name.tpl` | `data_keyname` | key_generate, key_upload | Reuse in ws-key forms; they duplicate the name field |
| `key-policies.tpl` | `data_whofield` | key_generate, key_edit, key_upload | Clean |
| `key-purpose.tpl` | none | key_generate, key_upload | Clean |
| `key-row.tpl` | `data_key` | key-table, instance | `.md` `copy` field wording stale; doc shows fingerprint, copies public key |
| `key-table.tpl` | `data_keys` | keys, workspace_settings, user_settings, user_edit, user-keys | Clean markup; `.md` page list omits user edit/settings and workspace settings |
| `kv.tpl` | `data_kv` | run | Clean |
| `line-chart.tpl` | `data_line_chart` | inventory, host | Clean |
| `logo.tpl` | none | index, header | Clean |
| `markdown_ask.tpl` | `data_form` | `Task\Form` | Clean; `.md` added in this pass |
| `matrix.tpl` | `data_matrix` | permissions | Foot CSS space-between, not left-aligned; use shared foot |
| `menu.tpl` | `data_menu` | Many rows/heads | Clean |
| `message.tpl` | `data_message` | thread pane | Clean |
| `meter.tpl` | `data_meter` | inventory, host | Clean |
| `notes-bell.tpl` | `$chrome` (`note/view`) | header | Clean; `.md` added in this pass |
| `page-head.tpl` | `data_head` | Many pages | Clean |
| `pager.tpl` | `data_pager` | runs view, secret reads, workflow | Clean |
| `pipeline-action.tpl` | `data_action` | folder | `.md` has no scope line; add one line |
| `pipeline-alert.tpl` | `data_findings` | folder | Clean |
| `pipeline-error.tpl` | `data_finding` | pipeline-alert | Clean |
| `prompt.tpl` | `data_prompt` | run, inventory, folder, workflows | Clean |
| `recents.tpl` | `data` | index | Clean |
| `role-picker.tpl` | `data_role` | user_edit, user_form | Clean; one admin/runner/viewer select, no admin checkbox |
| `run-as-field.tpl` | `data_runas` | schedules/_edit | Inline runs-as forms elsewhere duplicate this; extract a shared cell |
| `run-buttons.tpl` | `data_run` | page-head | Clean |
| `sched-builder.tpl` | `data.expression` | schedules/_edit | Clean |
| `sched-table.tpl` | `data_sched` | job page | `workflow_edit.tpl` duplicates this table and run-as form; reuse |
| `setup-trail.tpl` | `data_trail` | settings pages | Clean |
| `show-source.tpl` | `data_source` | folder, job | Clean |
| `sidebar-folders.tpl` | `data` | index | Clean |
| `sidebar-icon.tpl` | `data_icon` | sidebar-project | Clean |
| `sidebar-menu.tpl` | `data` | index | Clean |
| `sidebar-project.tpl` | `data_project` | sidebar-folders, sidebar-workspace | Clean |
| `sidebar-workflows.tpl` | `data_workflows` | sidebar-menu, sidebar-workspace-views | Clean |
| `sidebar-workspace-views.tpl` | `data` | index | Clean; workspace views/workflows stay here |
| `sidebar-workspace.tpl` | `data_workspace` | sidebar-folders | Clean |
| `space-mini.tpl` | `data_mini` | project-table | Clean |
| `space.tpl` | `data_space` | artifacts, folder | Clean |
| `state.tpl` | `data_state` | many | Clean |
| `table-row.tpl` | `data_row` | table | Clean |
| `table.tpl` | `data_table` | `Task\View` | Clean |
| `terminal.tpl` | `data_terminal` | run | Clean |
| `thread-row.tpl` | `data_row` | threads index | Clean |
| `tooling.tpl` | `data_tooling` | runs view | Clean |
| `tri.tpl` | `data_cell` | matrix | Clean |
| `user-keys.tpl` | `data_user_keys` | profile only | `.md` claims user edit uses it; user_edit and user_settings duplicate key blocks. Share a user SSH block component |
| `user-options.tpl` | `data_options` | run-as, schedules, workflow editor | Clean |
| `user.tpl` | `data_user` | many | Clean |
| `who-field.tpl` | `data_whofield` | project_edit, integration-field, key-policies | Clean |
| `who.tpl` | `data_who` | job, kv | Clean |
| `work.tpl` | `data_work` | message | Clean |
| `working.tpl` | `data_working` | message | Clean |
| `ws-key-dialogs.tpl` | `data_wsdialogs` | user_edit, user_settings, workspace_settings | Clean |
| `ws-key-foot.tpl` | `data_wsfoot` | ws-key-generate, ws-key-upload | Uses `btn-sm`; `.md` says page and dialog, actually dialog forms only and also user keys |
| `ws-key-generate.tpl` | `data_wsgen` | ws-key-dialogs | Doc stale (`folder`); duplicates key_generate fields; reuse key fields |
| `ws-key-upload.tpl` | `data_wsup` | ws-key-dialogs | Doc stale (`folder`/`dir`); duplicates key_upload fields; reuse key fields |

Doc-only theme files: `footer.md` and `icons.md` describe the shell/assets and
have no `.tpl`, which is intentional. `markdown_ask.md` and `notes-bell.md`
cover the two components that lacked docs. `modules/ask/templates/ask_results.tpl`
is a module partial with no `.md`.

Module components:

| Path | Input scope | Used by | Issues/action |
|------|-------------|---------|---------------|
| `modules/settings/templates/components/instance-foot.tpl` | none (closes instance-head) | instance.tpl | Clean |
| `modules/settings/templates/components/instance-head.tpl` | none | instance.tpl | Clean |
| `modules/settings/templates/components/integration-card.tpl` | `data_card` | integrations.tpl | Clean; uses form-foot full size on page |
| `modules/settings/templates/components/integration-env.tpl` | `data_env` | integration-card | Clean |
| `modules/settings/templates/components/integration-field.tpl` | `data_field` | integration-card | Clean |
| `modules/settings/templates/components/integration-switch.tpl` | `data_switch` | integration-field | Clean; telemetry duplicates switch markup instead of reusing a switch |
| `modules/settings/templates/components/project-table.tpl` | `data_projects` | workspace_settings.tpl | Clean; `.md` still mentions a Projects page |
| `modules/settings/templates/components/recursive-field.tpl` | `data_recursive` | workspace_new, workspace_settings, project_new, project_edit | Clean |
| `modules/user/templates/components/mcp-access.tpl` | `data_mcp` | user_edit.tpl | Nested New token form is `btn-sm`; three inline copyable spans duplicate `copyable.tpl`; `.md` lists dead fields |
| `modules/workflows/templates/components/pipenode.tpl` | `data_node` | workflow.tpl, workflow_run.tpl | Clean |
| `modules/workflows/templates/components/pipesub.tpl` | `data_sub` | pipenode.tpl | Clean |
| `modules/workflows/templates/components/stepeditor.tpl` | `data_editor` | workflow_new.tpl, workflow_edit.tpl | Clean; uses form-foot |
| `modules/workflows/templates/components/stepspace.tpl` | `data_space` | wfstep.tpl | Clean |
| `modules/workflows/templates/components/wfanswer.tpl` | `data_wfanswer` | workflows index, workflow.tpl | Clean |
| `modules/workflows/templates/components/wffold.tpl` | `data_wffold` | workflows index, workflow.tpl | Clean |
| `modules/workflows/templates/components/wfstep.tpl` | `data_step` | stepeditor.tpl | Clean |
| `modules/workflows/templates/components/wfthread.tpl` | `data_thread` | workflow_run.tpl, workflow.tpl | Clean |

## Prioritized next steps

1. **Fix the keys placeholder table bug.** In
   `phpfront/app/modules/settings/templates/instance.tpl:114,116` change
   `colspan="4"` to `colspan="3"` under the five-column `key-head`; add or
   reuse a test for the instance keys table.
2. **Extract a form-foot component.** Add a `Task\FormFoot` (or extend
   `Task\Buttons`) and `components/form-foot.tpl` for cancel/dialog-close,
   submit label, optional faint note and a `small` flag. Replace duplicated
   foot markup across the forms table, remove the legacy
   `<span></span><span class="actions">` wrappers, and delete the right-align
   overrides in `sidebar-settings.css`, `matrix.css`, `note.css` and
   `inventory-run.css`.
3. **Use `btn-sm` in dialogs and nested forms.** Update
   `workspace_settings.tpl` home/export dialogs, `workspaces.tpl` import
   dialog and `confirm.tpl`; keep `ws-key-foot.tpl` as the small dialog foot
   or migrate it to the new form-foot component.
4. **Collapse the two key form implementations.** Extract shared key fields
   (name, algorithm/bits, comment, purpose, who) for `key_generate.tpl` and
   `ws-key-generate.tpl`, and shared upload fields for `key_upload.tpl` and
   `ws-key-upload.tpl`. Update `ws-key-generate.md`, `ws-key-upload.md` and
   `ws-key-foot.md` to match.
5. **Fix MCP reuse and stale docs.** Replace the three copyable spans in
   `mcp-access.tpl` with `copyable.tpl` (add a `data-fill` or fill-value mode)
   and remove the dead fields from `mcp-access.md` and `mod_user_edit.php`.
   Remove the unused `Notice` entries and decide whether role/flags/agent
   should keep one `User saved` notice (as implemented) or restore per-area
   notices explicitly.
6. **Share schedule row and run-as markup.** Use one component for the
   inline runs-as `<select>` form and one for schedule flags/table rows across
   `sched-table.tpl`, `schedules/index.tpl` and `workflows/workflow_edit.tpl`;
   align `data-notice` text.
7. **Share the user SSH key blocks.** Move the personal/system or personal/
   granted `block-head` + `key-table` + `ws-key-dialogs` markup into a shared
   component used by `profile.tpl`, `user_edit.tpl` and `user_settings.tpl`;
   then correct `user-keys.md`.
8. **Remove or revive `folder-pick`.** `folder-pick.tpl`/`.md` has no
   include and its doc describes the removed user Folders form. Delete it and
   any `Task\Folders::choices()` remnant, or document the replacement.
9. **Finish the missing component docs.** `markdown_ask.md` and `notes-bell.md`
   added in this pass; document `ask_results.tpl` as the HTMX partial (or
   fold it into the ask component) and document the removed `askbar` component
   alongside the `.askbar-*` styles that remain for that fragment.
10. **Later extraction candidates.** Telemetry switch markup
    (`telemetry.tpl`) into a switch component; the repeated GET filter forms
    (`artifacts/index.tpl`, `runs/view.tpl`, `workflows/workflow.tpl`,
    `threads/index.tpl`) into a filter component; static option lists in
    schedules/workflows can stay local where they differ.

## Documentation corrections made in this pass

Updated stale statements in `docs/development.md`, `docs/guide/settings.md`,
`docs/guide/mcp.md`, `docs/guide/notes.md`, `docs/guide/workspaces.md`,
`docs/screenshots.md`, `docs/sitemap.md`, `key-head.md`, `key-row.md`,
`key-table.md`, `user-keys.md`, `mcp-access.md`, `ws-key-generate.md`,
`ws-key-upload.md`, `ws-key-foot.md` and added `markdown_ask.md` and
`notes-bell.md`. Screenshots under `docs/assets` are untouched.
