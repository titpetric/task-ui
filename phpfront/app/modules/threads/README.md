# Threads

Generated from the module by `atkins docs`. DO NOT EDIT.

![The tables this module reads](schema.svg)

mod_threads is the messenger: every thread the reader may see down the left, newest first, and the selected conversation on the right.

A thread is a note of the board, a prompt asked from a page, or a chat with another user: one table, one split. The selection is the `id` parameter, and a reader with none gets the box that starts a thread. The right pane is the same template the thread page draws, and the script swaps it through /threads/{id}?pane=1 without leaving the page.

The box is components/composer.tpl, which asks Claude or writes a note, and a chat's reply posts to /api/threads; the script refreshes the list and the pane in place.

## Pages

| Method | Path                          | Answered by                          |
|--------|-------------------------------|--------------------------------------|
| `GET`  | `/w/{workspace}/threads/{id}` | [`mod_thread.php`](mod_thread.php)   |
| `GET`  | `/threads/{id}`               | [`mod_thread.php`](mod_thread.php)   |
| `GET`  | `/w/{workspace}/threads`      | [`mod_threads.php`](mod_threads.php) |
| `GET`  | `/threads`                    | [`mod_threads.php`](mod_threads.php) |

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

### `comment_event`

Comment Event

| Column        | Type        | Key     |
|---------------|-------------|---------|
| `id`          | `text`      | primary |
| `comment_id`  | `text`      | indexed |
| `run_id`      | `text`      | indexed |
| `question_id` | `text`      | indexed |
| `seq`         | `integer`   | indexed |
| `kind`        | `TEXT`      |         |
| `tool_id`     | `text`      | indexed |
| `body`        | `text`      |         |
| `data`        | `text`      |         |
| `created_at`  | `timestamp` |         |

### `live_session`

Live Session

| Column           | Type        | Key     |
|------------------|-------------|---------|
| `thread_id`      | `text`      | primary |
| `user_id`        | `text`      | indexed |
| `user_name`      | `text`      |         |
| `claude_session` | `text`      |         |
| `dir`            | `text`      |         |
| `workspace_id`   | `text`      | indexed |
| `state`          | `TEXT`      | indexed |
| `error`          | `text`      |         |
| `started_at`     | `timestamp` |         |
| `last_turn_at`   | `timestamp` |         |
| `idle_at`        | `timestamp` | indexed |
| `created_at`     | `timestamp` |         |
| `updated_at`     | `timestamp` |         |

### `live_turn`

Live Turn

| Column        | Type        | Key     |
|---------------|-------------|---------|
| `id`          | `text`      | primary |
| `thread_id`   | `text`      | indexed |
| `question_id` | `text`      | indexed |
| `answer_id`   | `text`      | indexed |
| `user_id`     | `text`      | indexed |
| `user_name`   | `text`      |         |
| `state`       | `TEXT`      | indexed |
| `claude_uuid` | `text`      |         |
| `error`       | `text`      |         |
| `created_at`  | `timestamp` | indexed |
| `sent_at`     | `timestamp` |         |
| `answered_at` | `timestamp` |         |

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

### `thread_participant`

Thread Participant

| Column         | Type        | Key     |
|----------------|-------------|---------|
| `thread_id`    | `text`      | primary |
| `user_id`      | `text`      | primary |
| `user_name`    | `text`      |         |
| `last_read_at` | `timestamp` |         |
| `created_at`   | `timestamp` |         |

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

## Operations

### `Notes`

Notes reads and writes the thread and comment tables: the notes that start a thread, newest first, and the replies under them. A thread holds its opening comment, whose ID is the thread's, so the rows read back in the shape a note had: the thread's columns beside the comment's, the opening comment the note on top. A note of a channel is a board note; a note with a workspace is a prompt. What a page draws of one is Task\Note.

| Method                                            | What it does                                                                                                                                                                                                        |
|---------------------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `scope($keyword)`                                 | scope narrows a query by the workspace, at the keyword the caller is at.                                                                                                                                            |
| `session($id)`                                    | session returns a thread's Claude session state, empty when it has none.                                                                                                                                            |
| `threads($channel, $limit = self::LIMIT)`         | threads is the notes that start a thread of a channel, newest first.                                                                                                                                                |
| `timeline($limit = self::LIMIT)`                  | timeline is every board thread, newest first; a chat is listed by chats().                                                                                                                                          |
| `feed($filter = [], $limit = self::LIMIT)`        | feed is every board thread and prompt, the one whose conversation moved last first, narrowed by a place and the directories under it, a user, a state, an origin or words of the body. A chat is listed by chats(). |
| `live($limit = self::LIMIT)`                      | live is the board threads and prompts the agent is working on, newest first.                                                                                                                                        |
| `recent($limit = self::LIMIT)`                    | recent is the live threads and the ones that moved in the last hour, newest first.                                                                                                                                  |
| `chats($userID, $limit = self::LIMIT)`            | chats is the chat threads a user is in, newest message first, each with its peer, its last message and how much of it the user has not read.                                                                        |
| `participant($id, $userID)`                       | participant reports whether a user is in a chat thread.                                                                                                                                                             |
| `peer($id, $userID)`                              | peer is the other user of a chat thread, or its first user for a reader who is not in it.                                                                                                                           |
| `unread($id, $userID)`                            | unread is how many messages in a chat thread a user has not read.                                                                                                                                                   |
| `drop($id)`                                       | drop marks a thread deleted, which hides it from every listing.                                                                                                                                                     |
| `byUser($channel, $name, $limit = self::PROFILE)` | byUser is the board notes one user wrote, newest first, which a profile lists under Notes. The replies they wrote under someone else's note are not theirs to list: a profile lists threads, as the board does.     |
| `promptsByUser($name, $limit = self::PROFILE)`    | promptsByUser is the prompts one user asked, newest first.                                                                                                                                                          |
| `prompts($runID, $limit = self::PROMPTS)`         | prompts is the prompt threads asked about one run, newest first.                                                                                                                                                    |
| `inPlace($dir, $limit = self::PROMPTS)`           | inPlace is the prompts asked from one directory, about no run and no area.                                                                                                                                          |
| `ofArea($area, $limit = self::PROMPTS)`           | ofArea is the prompts asked from one page of the instance.                                                                                                                                                          |
| `ofWorkflowRun($runID, $limit = 5)`               | ofWorkflowRun is the prompts asked about one workflow run.                                                                                                                                                          |
| `promptsAbout($runIDs)`                           | promptsAbout is the prompts asked about many runs at once, newest first.                                                                                                                                            |
| `get($id)`                                        | get is one note by ID, or null for one that is gone.                                                                                                                                                                |
| `byRun($runID)`                                   | byRun is the thread a run belongs to, the parent for a reply's run.                                                                                                                                                 |
| `events($id)`                                     | events is what each run of a thread did, oldest first, by question and run.                                                                                                                                         |
| `runEvents($runID)`                               | runEvents is what one run did, oldest first.                                                                                                                                                                        |
| `usage($ids)`                                     | usage is what each thread read and wrote, and how many tools it called, by thread ID.                                                                                                                               |
| `lastEvent($id)`                                  | lastEvent is a thread's newest event ID, the stream's replay cursor.                                                                                                                                                |
| `forget($id)`                                     | forget removes what each run of a thread did from every listing and every reader.                                                                                                                                   |
| `replies($ids)`                                   | replies is the replies of many threads at once, oldest first, by thread.                                                                                                                                            |
| `post($user, $body, $parent = "")`                | post writes a note, or a reply when the parent is named. A reply holds the thread of the note it sits under. A new note opens the thread, its ID the thread's, and the kind reads its channel.                      |
| `title($body)`                                    | title is the first line of a body, cut short, as a thread names itself.                                                                                                                                             |
| `purge($id)`                                      | purge removes a note, every reply under it and their work, deleted or not.                                                                                                                                          |

### `Conversation`

Conversation is one thread as the pane reads it: its title, the messages, the agent picker, the reply box and the actions. Both the thread's own page and the right-hand pane of the Threads page read this one scope, so a swap of the pane and a reload of the page draw the same conversation and enforce the same permissions.

| Method                                         | What it does                                                                        |
|------------------------------------------------|-------------------------------------------------------------------------------------|
| `view($note, $chrome, $store, $split = false)` | view is one thread as pane.tpl reads it, or an error the pane shows.                |
| `title($note, $replies)`                       | title is a thread's opening as a heading: its first line, cut short.                |
| `fork($note, $store)`                          | fork is the thread this one branched out of, as pane.tpl links back to it, or null. |
| `meta($note, $agent, $chat)`                   | meta is the line under a title: what the thread is, where, and its state.           |
| `answers($note, $replies, $work)`              | answers is the reply each run wrote, by run ID.                                     |
| `status($note, $work, $chrome, $replies = [])` | status is the pinned line of a working thread, with the run it may end.             |
| `menu($note, $chrome)`                         | menu is the thread's own actions: a thread is deleted, never rewritten.             |
| `field()`                                      | field is the box under the conversation, as components/editor.tpl reads it.         |

### `Talk`

Talk is one thread as a conversation: the messages in the order they were said, each on the side of whoever said it. The reader's own messages take one side and everyone else's the other, which is the shape a spoken thread wants: a question, an answer, a question. A message that was spoken carries the recording it was spoken into, and an answer that was read out carries what it was read out as, so a thread is read and listened to the same way it happened.

| Method                                                                                      | What it does                                                                                                                                                                                                                                                                                                                                                           |
|---------------------------------------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `messages($note, $replies, $chrome, $seen = null, $work = [], $answers = [], $status = [])` | messages is the thread and its replies, oldest first, as the template reads them. An answer the session read out is named by the recording the question was spoken into, `<clip>.<n>.reply.wav`, which is what the brief in docs/guide/voice.md tells the session to write. The row does not hold it, so the folder is listed once and the answers take what is there. |
| `hand(&$out, $answers)`                                                                     | hand hides a question's run once its answer carries it.                                                                                                                                                                                                                                                                                                                |
| `attach(&$out, $work, $answers, $status = [])`                                              | attach puts each run's work under the answer it wrote, and a live run's state in its bubble.                                                                                                                                                                                                                                                                           |
| `live($run, $status)`                                                                       | live is a working run as its answer draws it: state, latest text, tools and subagents.                                                                                                                                                                                                                                                                                 |
| `quote($text)`                                                                              | quote is the latest text of a live run drawn as one block quote, each line cited, the ask fence cut.                                                                                                                                                                                                                                                                   |
| `joins($note, $reply)`                                                                      | joins reports whether a note and the reply after it are one recording.                                                                                                                                                                                                                                                                                                 |
| `opening($note, $replies)`                                                                  | opening is what a thread is read as: the transcript of its first message.                                                                                                                                                                                                                                                                                              |
| `spokenFor($note, $replies)`                                                                | spokenFor is the answers of a voice thread that were read out, by their place in the thread: an empty list for a thread nobody spoke.                                                                                                                                                                                                                                  |
| `className($mine, $agent, $working)`                                                        | className is the class of a message: whose side it is on, and whether it is being written.                                                                                                                                                                                                                                                                             |
| `message($note, $chrome, $seen = null)`                                                     | message is one thing somebody said, as the thread template reads it.                                                                                                                                                                                                                                                                                                   |
| `said($note)`                                                                               | said is what a message shows: the transcription where one was spoken, and the body otherwise. A spoken message's body carries what the agent needs beside the words - where the clip is, and the brief the session opens on - and none of that was said by anyone.                                                                                                     |
| `audio($note)`                                                                              | audio is the URL the message plays from, or the empty string where nothing was recorded.                                                                                                                                                                                                                                                                               |
| `url($path)`                                                                                | url is a file of the artifact tree as the player reads it, by byte range.                                                                                                                                                                                                                                                                                              |

### `Timeline`

Timeline is the list the Threads page draws: one row per thread, newest first, whatever started it. A row says who said the first thing, when, what it was, how it is going and how many messages came after. What it does not say is the conversation: that is Talk, on the thread's own page.

| Method                                                                         | What it does                                                                            |
|--------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------|
| `row($note, $replies, $chrome, $seen = null, $selectedID = "", $usage = null)` | row is one thread as components/thread-row.tpl reads it.                                |
| `visible($note, $chrome)`                                                      | visible reports whether the reader may read a root note of the feed.                    |
| `chat($row, $chrome, $selectedID = "")`                                        | chat is one chat thread as components/thread-row.tpl reads it.                          |
| `context($usage)`                                                              | context is the share of the context window a thread used, as a row scans it.            |
| `ends($chrome, $id)`                                                           | ends reports whether the reader may stop the run behind a working thread.               |
| `kind($note)`                                                                  | kind names what started the thread: a recording, a prompt asked from a page, or a note. |
| `heard($note, $replies)`                                                       | heard reports whether any message of the thread was spoken or read out.                 |
| `lastAt($note, $replies)`                                                      | lastAt is when the thread last moved: its newest reply, or the thread itself.           |

### `Work`

Work is what Claude did on one thread: each run's status, text, thinking, tool calls and results, grouped by the message that started the run.

| Method                         | What it does                                                                                                                                                        |
|--------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `byQuestion($events, $chrome)` | byQuestion is the thread's runs, by the ID of the message that started each.                                                                                        |
| `run($question, $id)`          | run is one run of a thread as the template reads it.                                                                                                                |
| `agents($events)`              | agents is the subagents a run started, in order, with their task, kind and result.                                                                                  |
| `todoList($input)`             | todoList is the checklist a TodoWrite call wrote, as the answer draws it.                                                                                           |
| `todos($events)`               | todos is the checklist a run wrote last, which replaces the one before it.                                                                                          |
| `stats($events)`               | stats is a run's context line: what the model read and wrote, and how many tools it called. A run still working has the tool count alone.                           |
| `tools($events)`               | tools is how many tool calls a run made.                                                                                                                            |
| `noTrace()`                    | noTrace is the trace of a run whose events hold no usable time.                                                                                                     |
| `trace($events)`               | trace is how a run spent its time: each gap between two events is a segment with the state and label the event before it set, and the states add those segments up. |
| `traceLabel($event)`           | traceLabel is the line a segment's tooltip names the work with.                                                                                                     |
| `category($event)`             | category is the trace a status or an activity event belongs to, "" for one that names none.                                                                         |
| `span($ms)`                    | span is a duration as a line reads it: milliseconds, seconds, or minutes and seconds.                                                                               |
| `stamp($value)`                | stamp is an event's time as milliseconds, 0 where the row holds none.                                                                                               |
| `progress($events)`            | progress is the last text a live run printed, as its source, which its answer renders.                                                                              |
| `usage($events)`               | usage is what a thread read and wrote across every run, and how many tools it called.                                                                               |
| `size($n)`                     | size is a token count as a reader scans it.                                                                                                                         |
| `status($events)`              | status is the last state a run reported, or an empty one.                                                                                                           |
| `withoutStatus($events)`       | withoutStatus drops the records the page draws elsewhere.                                                                                                           |
| `event($row, $chrome)`         | event is one record of a run as the template reads it.                                                                                                              |
| `agent($input)`                | agent is a subagent's task, kind and brief from a Task tool's input.                                                                                                |
| `json($value)`                 | json is a tool's input as the card shows it.                                                                                                                        |
| `cut($text)`                   | cut is text as a card holds it, marked where it was cut.                                                                                                            |

---

The tables come from `tables()` on `mod_thread`, `mod_threads`. The operations are the classes of `storage/`, which hold every statement this module runs.
