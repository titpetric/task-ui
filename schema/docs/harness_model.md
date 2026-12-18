# Harness Model

Harness Model.

| Name          | Type     | Key | Comment       |
|---------------|----------|-----|---------------|
| id            | char(26) | PRI | ID            |
| name          | varchar  | MUL | Name          |
| harness       | varchar  |     | Harness       |
| model_id      | char(26) | MUL | Model ID      |
| default_combo | boolean  |     | Default Combo |
| created_at    | datetime |     | Created At    |
| updated_at    | datetime |     | Updated At    |
