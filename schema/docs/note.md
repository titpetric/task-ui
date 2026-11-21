# Note

Note.

| Name                  | Type     | Key | Comment               |
|-----------------------|----------|-----|-----------------------|
| id                    | char(26) | PRI | ID                    |
| channel               | varchar  | MUL | Channel               |
| parent_id             | char(26) | MUL | Parent ID             |
| user_id               | char(26) | MUL | User ID               |
| user_name             | varchar  |     | User Name             |
| body                  | varchar  |     | Body                  |
| mentions              | varchar  |     | Mentions              |
| state                 | varchar  | MUL | State                 |
| run_id                | char(26) | MUL | Run ID                |
| created_at            | datetime |     | Created At            |
| updated_at            | datetime |     | Updated At            |
| about_run_id          | char(26) | MUL | About Run ID          |
| about_workflow_run_id | char(26) | MUL | About Workflow Run ID |
| agent                 | varchar  | MUL | Agent                 |
| area                  | varchar  |     | Area                  |
| edited_at             | datetime |     | Edited At             |
| fork_of               | varchar  |     | Fork Of               |
| origin                | varchar  | MUL | Origin                |
| deleted_at            | datetime | MUL | Deleted At            |
| audio_path            | varchar  |     | Audio Path            |
| spoken                | varchar  |     | Spoken                |
| workspace_id          | char(26) | MUL | Workspace ID          |
| dir                   | varchar  | MUL | Dir                   |
