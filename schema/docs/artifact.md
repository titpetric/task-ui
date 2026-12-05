# Artifact

Artifact.

| Name         | Type     | Key | Comment      |
|--------------|----------|-----|--------------|
| id           | char(26) | PRI | ID           |
| run_id       | char(26) | MUL | Run ID       |
| folder       | varchar  | MUL | Folder       |
| job          | varchar  | MUL | Job          |
| name         | varchar  |     | Name         |
| path         | varchar  | MUL | Path         |
| byte_size    | bigint   |     | Byte Size    |
| content_type | varchar  |     | Content Type |
| created_at   | datetime | MUL | Created At   |
| commit_id    | varchar  | MUL | Commit ID    |
| user_name    | varchar  |     | User Name    |
| workspace_id | char(26) | MUL | Workspace ID |
