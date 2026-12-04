# Thread

Thread.

| Name                  | Type     | Key | Comment               |
|-----------------------|----------|-----|-----------------------|
| id                    | char(26) | PRI | ID                    |
| workspace_id          | char(26) | MUL | Workspace ID          |
| project_id            | char(26) | MUL | Project ID            |
| folder                | varchar  | MUL | Folder                |
| kind                  | varchar  |     | Kind                  |
| title                 | varchar  |     | Title                 |
| user_id               | char(26) | MUL | User ID               |
| user_name             | varchar  |     | User Name             |
| agent                 | varchar  |     | Agent                 |
| state                 | varchar  | MUL | State                 |
| run_id                | char(26) | MUL | Run ID                |
| about_run_id          | char(26) | MUL | About Run ID          |
| about_workflow_run_id | char(26) | MUL | About Workflow Run ID |
| origin                | varchar  | MUL | Origin                |
| area                  | varchar  |     | Area                  |
| fork_of               | varchar  |     | Fork Of               |
| report_markdown       | varchar  |     | Report Markdown       |
| deleted_at            | datetime | MUL | Deleted At            |
| created_at            | datetime |     | Created At            |
| updated_at            | datetime |     | Updated At            |
