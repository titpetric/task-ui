# Folders

Generated from the module by `atkins docs`. DO NOT EDIT.

![The tables this module reads](schema.svg)

## Pages

| Method | Path   | Answered by                        |
|--------|--------|------------------------------------|
| `GET`  | `/f`   | [`mod_folder.php`](mod_folder.php) |
| `GET`  | `/f/*` | [`mod_folder.php`](mod_folder.php) |

## The data model

### `comment`

Comment

| Column       | Type        | Key     |
|--------------|-------------|---------|
| `id`         | `text`      | primary |
| `thread_id`  | `text`      | indexed |
| `user_id`    | `text`      | indexed |
| `user_name`  | `text`      |         |
| `body`       | `text`      |         |
| `mentions`   | `text`      |         |
| `spoken`     | `text`      |         |
| `audio_path` | `text`      | indexed |
| `state`      | `TEXT`      |         |
| `run_id`     | `text`      | indexed |
| `agent`      | `text`      |         |
| `edited_at`  | `timestamp` |         |
| `created_at` | `timestamp` |         |

### `key_info`

Key Info

| Column               | Type        | Key     |
|----------------------|-------------|---------|
| `name`               | `text`      | primary |
| `purpose`            | `TEXT`      | indexed |
| `algo`               | `text`      |         |
| `bits`               | `integer`   |         |
| `fingerprint`        | `text`      | indexed |
| `scope`              | `text`      | indexed |
| `comment`            | `text`      |         |
| `created_at`         | `timestamp` |         |
| `updated_at`         | `timestamp` |         |
| `backup`             | `text`      |         |
| `backup_fingerprint` | `text`      |         |
| `rotated_at`         | `timestamp` |         |

### `key_role`

Key Role

| Column       | Type        | Key     |
|--------------|-------------|---------|
| `id`         | `text`      | primary |
| `key_name`   | `text`      | indexed |
| `role`       | `TEXT`      | indexed |
| `created_at` | `timestamp` |         |

### `key_user`

Key User

| Column       | Type        | Key     |
|--------------|-------------|---------|
| `id`         | `text`      | primary |
| `key_name`   | `text`      | indexed |
| `user_name`  | `text`      | indexed |
| `created_at` | `timestamp` |         |

### `run`

Run

| Column           | Type        | Key     |
|------------------|-------------|---------|
| `id`             | `text`      | primary |
| `folder`         | `text`      | indexed |
| `job`            | `text`      | indexed |
| `user_id`        | `text`      | indexed |
| `user_name`      | `text`      |         |
| `state`          | `TEXT`      | indexed |
| `exit_code`      | `integer`   |         |
| `forced`         | `integer`   |         |
| `scheduled`      | `integer`   |         |
| `term_cols`      | `integer`   |         |
| `term_rows`      | `integer`   |         |
| `cast_path`      | `text`      |         |
| `reason`         | `text`      |         |
| `started_at`     | `timestamp` | indexed |
| `finished_at`    | `timestamp` |         |
| `created_at`     | `timestamp` |         |
| `updated_at`     | `timestamp` |         |
| `dir`            | `text`      |         |
| `args`           | `text`      |         |
| `target`         | `text`      |         |
| `batch_id`       | `text`      | indexed |
| `message`        | `text`      |         |
| `title`          | `text`      |         |
| `parent_id`      | `text`      | indexed |
| `parent_kind`    | `text`      |         |
| `claude_session` | `text`      |         |
| `workspace_id`   | `text`      | indexed |

### `run_summary`

Run Summary

| Column       | Type        | Key     |
|--------------|-------------|---------|
| `run_id`     | `text`      | primary |
| `summary`    | `text`      |         |
| `user_name`  | `text`      |         |
| `created_at` | `timestamp` |         |

### `schedule`

Schedule

| Column         | Type        | Key     |
|----------------|-------------|---------|
| `id`           | `text`      | primary |
| `folder`       | `text`      | indexed |
| `job`          | `text`      | indexed |
| `user_id`      | `text`      | indexed |
| `user_name`    | `text`      |         |
| `expression`   | `text`      |         |
| `enabled`      | `integer`   | indexed |
| `last_run_at`  | `timestamp` |         |
| `next_run_at`  | `timestamp` | indexed |
| `created_at`   | `timestamp` |         |
| `updated_at`   | `timestamp` |         |
| `source`       | `text`      |         |
| `target`       | `text`      |         |
| `args`         | `text`      |         |
| `triage`       | `integer`   |         |
| `workflow_id`  | `text`      | indexed |
| `workspace_id` | `text`      | indexed |

### `thread`

Thread

| Column                  | Type        | Key     |
|-------------------------|-------------|---------|
| `id`                    | `text`      | primary |
| `workspace_id`          | `text`      | indexed |
| `project_id`            | `text`      | indexed |
| `folder`                | `text`      | indexed |
| `kind`                  | `TEXT`      |         |
| `title`                 | `text`      |         |
| `user_id`               | `text`      | indexed |
| `user_name`             | `text`      |         |
| `agent`                 | `text`      |         |
| `state`                 | `TEXT`      | indexed |
| `run_id`                | `text`      | indexed |
| `about_run_id`          | `text`      | indexed |
| `about_workflow_run_id` | `text`      | indexed |
| `origin`                | `text`      | indexed |
| `area`                  | `text`      |         |
| `fork_of`               | `text`      |         |
| `report_markdown`       | `text`      |         |
| `deleted_at`            | `timestamp` | indexed |
| `created_at`            | `timestamp` |         |
| `updated_at`            | `timestamp` |         |

### `thread_artifact`

Thread Artifact

| Column       | Type        | Key     |
|--------------|-------------|---------|
| `thread_id`  | `text`      | primary |
| `comment_id` | `text`      | indexed |
| `path`       | `text`      | primary |
| `kind`       | `text`      |         |
| `created_at` | `timestamp` |         |

### `user`

User

| Column        | Type        | Key     |
|---------------|-------------|---------|
| `id`          | `text`      | primary |
| `name`        | `text`      | indexed |
| `role`        | `TEXT`      |         |
| `folders`     | `text`      |         |
| `created_at`  | `timestamp` |         |
| `updated_at`  | `timestamp` |         |
| `admin`       | `boolean`   |         |
| `mcp`         | `boolean`   |         |
| `agent_reply` | `boolean`   |         |

### `workspace`

Workspace

| Column            | Type        | Key     |
|-------------------|-------------|---------|
| `id`              | `text`      | primary |
| `folder`          | `text`      | indexed |
| `title`           | `text`      |         |
| `description`     | `text`      |         |
| `created_at`      | `timestamp` |         |
| `updated_at`      | `timestamp` |         |
| `home_project_id` | `text`      | indexed |
| `home_url`        | `text`      |         |
| `home_branch`     | `text`      |         |
| `hours`           | `text`      |         |
| `shallow`         | `boolean`   |         |
| `sidebar_limit`   | `integer`   |         |
| `sort`            | `integer`   |         |

## Operations

This module owns no data model of its own. It reads the instance's tables through `code/Task`.

---

The tables come from `tables()` on `mod_folder`. The operations are the classes of `storage/`, which hold every statement this module runs.
