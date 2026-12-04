# Comment

Comment.

| Name       | Type     | Key | Comment    |
|------------|----------|-----|------------|
| id         | char(26) | PRI | ID         |
| thread_id  | char(26) | MUL | Thread ID  |
| user_id    | char(26) | MUL | User ID    |
| user_name  | varchar  |     | User Name  |
| body       | varchar  |     | Body       |
| mentions   | varchar  |     | Mentions   |
| spoken     | varchar  |     | Spoken     |
| audio_path | varchar  | MUL | Audio Path |
| state      | varchar  |     | State      |
| run_id     | char(26) | MUL | Run ID     |
| agent      | varchar  |     | Agent      |
| edited_at  | datetime |     | Edited At  |
| created_at | datetime |     | Created At |
