# Live Session

Live Session.

| Name           | Type     | Key | Comment        |
|----------------|----------|-----|----------------|
| thread_id      | char(26) | PRI | Thread ID      |
| user_id        | char(26) | MUL | User ID        |
| user_name      | varchar  |     | User Name      |
| claude_session | char(26) |     | Claude Session |
| dir            | varchar  |     | Dir            |
| workspace_id   | varchar  | MUL | Workspace ID   |
| state          | varchar  | MUL | State          |
| error          | varchar  |     | Error          |
| started_at     | datetime |     | Started At     |
| last_turn_at   | datetime |     | Last Turn At   |
| idle_at        | datetime | MUL | Idle At        |
| created_at     | datetime |     | Created At     |
| updated_at     | datetime |     | Updated At     |
