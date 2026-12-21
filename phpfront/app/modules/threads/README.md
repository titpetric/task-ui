# Threads

Generated from the module by `atkins docs`. DO NOT EDIT.

mod_threads is the messenger: every thread the reader may see down the left, newest first, and the selected conversation on the right.

A thread is a message on the board, a prompt asked from a page, or a chat with another user: one table, one split. The selection is the `id` parameter, and a reader with none gets the box that starts a thread. The right pane is the same template the thread page draws, and the script swaps it through /threads/{id}?pane=1 without leaving the page.

The box is components/composer.tpl, which asks Claude or starts a thread, and a chat's reply posts to /api/threads; the script refreshes the list and the pane in place.

## Pages

| Method | Path | Answered by |
|--------|------|-------------|
| `GET` | `/w/{workspace}/threads/{id}` | [`mod_thread.php`](mod_thread.php) |
| `GET` | `/threads/{id}` | [`mod_thread.php`](mod_thread.php) |
| `GET` | `/w/{workspace}/threads` | [`mod_threads.php`](mod_threads.php) |
| `GET` | `/threads` | [`mod_threads.php`](mod_threads.php) |
## Operations

This module owns no classes of its own. It reads the instance's tables
through `code/Task`.

---

The operations are the classes of `storage/` and `code/`, which hold every
statement and every rule this module runs.
