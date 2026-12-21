# Threads

Every prompt is a thread. A question from a folder's **Prompt** box, a run's page, a workflow step or `ask_prompt` starts one, and the page at `/threads/<id>`, or `/w/<workspace>/threads/<id>` in a named workspace, holds the question, what Claude did and its answer.

## Asking

The Threads page is a list and a conversation side by side: the threads the reader may see down the leading side, the selected thread on the other. A row opens `/threads/<id>`, or `/w/<workspace>/threads/<id>` in a named workspace, without leaving the page, and the address follows, so Back returns to the box that starts a thread.

The page does not scroll: the header, the sidebar and the rail stay put, and the thread list and the conversation scroll in their own columns. A reader above the newest message gets a button back to it, above the box, which lists the talk again without a jump through the backlog.

The box is one rounded prompt on every page that starts a message: the Threads page, a folder, a run, a workspace and a workflow. Its controls sit inside the border, and the box takes the focus ring as one surface. It names the place it asks in and sets the agent a reply is posted as. The place picker lists the workspaces and projects; a directory inside one is Claude's to choose, or read from the page the prompt came from. The agent is a user with **Respond to mentions as an agent** set; it names who answers, and the thread keeps it for every later question. The run still works as the user who asked, with that user's permissions and token, so picking an agent never grants the agent's rights. The new-thread box takes a recording: the microphone opens the voice window, and its transcript and clip land in the box, the words editable before Send.

Every form marked `data-send` posts one message. An ask posts `/api/prompts` with `folder`, `dir`, `prompt`, `agent` and `origin`; a note posts `/api/threads` with `kind: "note"`; a chat posts `/api/threads`. The page goes to the thread the API answers, which is the thread's page. A prompt box lists the last 20 threads of its place, and **Threads in this place** opens the filtered Threads page.

## Answering a form

An agent's message may hold an `ask` form (see [Asks](forms.md)). A form that names a job keeps its **Run** button; every other form in a thread's pane fills the reply box as its answers change, a bold title line, then one `- label: answer` line for each field the form shows, the chosen options by their labels and a reason in brackets. The form's button writes them again and moves the cursor into the reply. The reply stays editable, and changing a form answer rewrites it from the form's answers. **Send** posts it as the reader's message; in a prompt thread the agent reads it and answers again. A reply whose ask form the dialect refuses is not posted. A live turn tells the agent once and takes the answer again; a second refusal ends the turn failed, the reason on the message. A form in a note outside a thread pane still submits to the sink.

A thread opened for a failed run shows a `reply` badge in the list while the agent's answer is the last message and the run behind it is not working. A failure waiting on its starter reads like unread mail.

## The Claude run

A prompt thread keeps one Claude Code process, `task-ui agent live`, reading stream-json turns and writing its events back. The process waits ten minutes for a turn before it stops. The session row stays idle, and the next turn starts a process on the same Claude session, the context kept. A restart waits for the turn in flight to answer before it stops the process, and asks a turn still going at the drain's end again in the thread on the same session; the reload icon beside a finished answer runs its question again. A server killed before it shut down asks nothing, and the turn and its answer end failed; the reply before the failed answer then offers **Continue**, which takes the answer away and asks the reply again, and the failed answer offers **Resume**, which asks the question it answered. The board stores each event as the turn goes, so the thread page shows the state of the work without waiting for the end: `status`, `text`, `thinking`, `tool_use`, `tool_result`, `system` and `result`, the same records `@claude-prompt` writes to `TASK_UI_TRANSCRIPT` when no live session serves the thread. Claude's bubble is made when the run starts and its answer fills it, drawn on the agent's side with an **agent** chip, even when the agent answers as the asker's own user. The bubble carries the run: a line with what Claude is doing now and how long it has run, the text it last printed in place of the text before, rendered by the server as the same HTML a reload draws, the checklist it last wrote, the tool count as it rises, and a line for each subagent it starts, which opens on click for that subagent's brief and result. **Stop** and **Kill** sit on that line. A finished answer carries one line of how the run spent its time, a stacked bar of thinking, tool calls and waiting in their own colours, and one faint line under it of what the run read and wrote and how many tools it called; the bar switches between duration and count, grouped by state, and time, which draws each event with its own width; a segment names itself on hover, and the transcript is not drawn as a log. The thread's head sums the runs: context read, output, tool calls and cost.

A working thread's row in the list shows **Stop** too, so a turn is ended without opening its thread. Stop and Kill on a live turn end the thread's process, fail the turn and keep the Claude session for the next reply. On a run of an instance without live sessions they send SIGHUP and SIGTERM to the run's process group; Kill sends the same and then SIGKILL after the grace period. The process group is the whole tree: a script, the job it starts and the commands under that. The jobs table and a run's own page have the same two actions.

## Branches

A message that names another agent with `@` branches the thread: the named agent answers in a thread of its own, made at once, with the last reply quoted above the message and `fork_of` naming the thread it came from. The fork's head links back to that thread, and the branch answers with the agent it names. One message naming several agents makes one branch each, and the runs go side by side.

The thread's own agent answers in place when a message names it. A message naming a person who is no agent starts nothing, and waits for that person. An agent's own message follows the same rule, so an agent that names another agent starts it and an agent that reports starts no run.

A run is given the thread's ID in `TASK_UI_PROMPT_THREAD`, and the branch's parent in `TASK_UI_PROMPT_FORK`, with its own question. It reads the rest with the task tools `read_thread`, an outline, and `read_message`, one message in full; without those tools the whole thread is in `TASK_UI_PROMPT` as before. The agent's own Claude runs go side by side and take no slot from the machine.

The page follows the thread over Server-Sent Events at `/api/sse/thread/<id>`. Each work event writes an `id:`, the page opens the stream at the newest event it rendered (`data-last-event`), and the handler replays what the store holds after that cursor before subscribing. A short sweep of the store covers a bus that dropped events. A reload mid-run renders the stored transcript, and a reconnect picks up where the page left off.

## The list

`/threads` lists every thread the reader may see at the root, and `/w/<workspace>/threads` one workspace's, the working threads first and the rest newest first: board notes with `note/view`, prompts with `prompt/view` in a place the reader sees, and chats they are in. The search box narrows the list by words of the body, and **+ Filters** adds a place, a state and a user. Press `/` to reach the search box. A selected row is marked in the list, and **All threads** on a thread's own page returns to it. Recents and the dashboard show a working thread at the top with a pulsing marker, the number of replies and the context it read, and they do not also list its Claude run. A thread, a run or a workflow that is working now comes before the rest; the rest are ordered by the last time their row changed, not when they started.

`GET /w/<workspace>/threads?id=<id>` answers a redirect to `/w/<workspace>/threads/<id>`, and `/threads?id=<id>` to `/threads/<id>`, so an old link and a stale history entry both land on the conversation.

## API

| Request                                                                       | What it answers                                                                                                                                                                                              |
|-------------------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `GET /api/threads?threads=1&workspace=&folder=&user=&state=&q=&live=1&limit=` | `{unread, chats, threads}`, the conversations the reader may see; `live=1` keeps open and working threads and the ones finished in the last hour                                                             |
| `GET /api/threads/{id}`                                                       | a prompt or a note as `{thread, fork, agent, agents, messages, runs}`, `runs` grouping the events under the question that started each one, and `fork` the thread a branch came from; a chat keeps its shape |
| `POST /api/threads/{id}/agent`                                                | `{agent}`: changes the agent of a thread, by its author or an admin, and refused while it works                                                                                                              |

MCP serves `list_threads` and `read_thread` over the same API (see [MCP](mcp.md)).
