# User Agent Profile

User Agent Profile.

| Name          | Type     | Key | Comment       |
|---------------|----------|-----|---------------|
| user_id       | char(26) | PRI | User ID       |
| harness       | varchar  |     | Harness       |
| provider      | varchar  |     | Provider      |
| base_url      | varchar  |     | Base URL      |
| model         | varchar  |     | Model         |
| default_agent | boolean  | MUL | Default Agent |
| system_prompt | varchar  |     | System Prompt |
| created_at    | datetime |     | Created At    |
| updated_at    | datetime |     | Updated At    |
| combo_id      | char(26) | MUL | Combo ID      |
