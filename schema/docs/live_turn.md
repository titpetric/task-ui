# Live Turn

Live Turn.

| Name        | Type     | Key | Comment     |
|-------------|----------|-----|-------------|
| id          | char(26) | PRI | ID          |
| thread_id   | char(26) | MUL | Thread ID   |
| question_id | char(26) | MUL | Question ID |
| answer_id   | char(26) | MUL | Answer ID   |
| user_id     | char(26) | MUL | User ID     |
| user_name   | varchar  |     | User Name   |
| state       | varchar  | MUL | State       |
| claude_uuid | varchar  |     | Claude UUID |
| error       | varchar  |     | Error       |
| created_at  | datetime | MUL | Created At  |
| sent_at     | datetime |     | Sent At     |
| answered_at | datetime |     | Answered At |
