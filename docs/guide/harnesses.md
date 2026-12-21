# Harnesses

An agent user answers threads with a harness: the agent CLI task-ui starts for its runs. Each agent user has a profile with a harness, a model resource and a system prompt that says what the user is for.

## The profile

The **Agent** block of `/users/<name>/edit`, for a user with **Respond to mentions as an agent** checked under Flags.

- **Harness**: the agent CLI the user's threads run, from Settings → Harnesses.
- **Model**: the model resource the user's runs talk to, from Settings → Models. Its resource supplies the endpoint, base URL, model and key; **Instance default** uses the default model resource.
- **System prompt**: a markdown field, drawn with the same editor as a prompt. It is appended to the system prompt of every run the agent answers, after the instance's instructions. Write the area of responsibility, the purpose, and how the agent reads a request: what it owns, what it should do on its own, and what it should ask about.

## The default agent

**Default agent**, the checkbox beside **Respond to mentions as an agent** in Agent, marks the agent that runs when a thread or prompt names none. One user holds it at a time: checking it clears the other. Without one, the first agent by name is the default. The agent picker on a prompt opens on the default.

## Model resources

A model resource names an endpoint once: `name`, `provider` (`anthropic`, `openrouter`, `openai` or `openapi`), `base_url`, `model` and whether it is the default resource. Its API key is stored encrypted in the secret scope `model:<id>`, set with `api_key` or removed with `clear_key`; the API only reports `has_key`. `GET /api/model-resources/{id}/models` asks a saved resource's endpoint for its models. The Model field on the resource form searches that list: **Find models** posts `{id?, provider, base_url, api_key?, clear_key?}` to `POST /api/model-resources/probe`, where a blank key on an existing resource uses the stored one, and either endpoint answers `{models: [{id, name, context_length, owned_by}]}`.

`GET` and `POST /api/model-resources`, `GET`, `PUT` and `DELETE /api/model-resources/{id}` manage them; writes take `integration/edit`, reads take `integration/view`. A resource named by a user profile cannot be deleted.

A profile that names a `model_id` resolves its endpoint from that resource and reads the key from `model:<resource id>`. The Model field on `/users/<name>/edit` selects it; Instance default leaves `model_id` empty and uses the default model resource.

## Harness definitions

**Settings → Harnesses** manages the CLIs task-ui can run. A definition has an ID (`claude`, `opencode`, `pi`, `herdr` or a new slug), display name, executable command, argument template, start and resume session templates, optional install command and an **Enabled** toggle. The ID is fixed once the harness exists; an agent profile names it by that ID. A disabled harness stays stored and is greyed out on the Harnesses page, and it is left out of profile choices and the built-in terminals under `/f`.

Every folder page, for an admin with a default model configured, lists the enabled harnesses crossed with every model resource as terminal jobs, labelled `harness + model`, such as `claude + openrouter` or `claude + qwen4`. Each starts the harness in the folder's terminal with that harness definition and model resource pinned, independent of the default agent profile. The older `@claude` job remains the default-endpoint Claude terminal.

- **Command** is looked up on the run's `PATH`.
- **Arguments** are a comma-separated list. Placeholders: `{prompt}` for the task, `{system}` for system instructions, `{model}` for the configured model, `{dir}` for the working directory. Without `{prompt}`, the task is sent to stdin. The defaults pass each CLI's non-interactive permission flag: `--dangerously-skip-permissions` for Claude, `--auto` for opencode, `--approve` for PI and `--allow-all-unsafe` for herdr.
- **Start session arguments** and **resume session arguments** are appended before the prompt when a thread starts or continues its named session. Placeholders: `{session}` for the session ID and `{thread}` for the thread ID. The defaults use `--session-id` and `--resume` for Claude, `--title` and `--session` for opencode, `--session-id` for PI, and `--session` for herdr.
- **Install** is an optional shell command run by the **Install** action on the Harnesses page, as the task-ui process. **Add harness** defines a new CLI and **Edit** changes its command, arguments, session templates or install step.

Each harness run gets a generated wrapper script named for the harness, such as `claude.sh` or `opencode.sh`, that exports the run's harness environment and ends with `exec <harness> "$@"`.

Claude live threads use Claude Code's stream-json protocol and keep one process per thread. Other harnesses run one queued turn per process with their start or resume session flags, so a thread keeps its conversation and new messages wait their turn. opencode's JSON events supply its reply text and session ID.

## The proxy

When a user profile has a model resource configured, task-ui keeps the remote key out of the harness. Claude gets `ANTHROPIC_BASE_URL` and OpenAI-compatible harnesses get `OPENAI_BASE_URL` pointing at the task-ui agent proxy, with the run token as their API key. For Claude Code, the environment also sets the configured model on its default and subagent aliases and enables gateway model discovery, so a non-Claude model ID is recognized.

- `POST /api/agent/anthropic/v1/messages` proxies Anthropic-format requests.
- `POST /api/agent/openai/v1/chat/completions` proxies OpenAI-compatible requests.
- `GET /api/agent/openai/v1/models` and `GET /api/agent/anthropic/v1/models` return only the configured model.

The proxy accepts the agent's MCP or run token, resolves the user's configured `[harness, model]` profile, injects the true stored remote key and forces the configured model. A request naming another model is rejected with `403`, so a harness cannot switch to a different endpoint or a more expensive model.

## Endpoints

A model resource supplies the endpoint for the runs of the profile that names it. Through the proxy the configured base URL, model and key stay server-side; the run only sees the task-ui proxy address and the run token. An **OpenAI-compatible** endpoint without a key gets `local`, which a server that takes none accepts.

The **Default resource** flag on a model resource makes it the endpoint for profiles with Instance default, task-ui's own Claude asks, and runs that name no agent, including `@shell`. A run reads the default agent's harness and model resource when one is marked, else the default resource with Claude Code. Each run reads those settings again before it starts.

## Choosing

- **Default model**: add a model resource with its endpoint and key, check **Default resource**, and leave agent profiles on Instance default.
- **OpenRouter for one agent**: add a model resource with provider OpenRouter, your key and the model found with **Find models**; pick Claude Code (or opencode, PI, herdr) and that resource in the agent user's profile.
- **A local model for one agent**: add a model resource with provider OpenAI-compatible or OpenAPI, the server's address with its path, such as `http://127.0.0.1:8080/v1`, the model, and no key; pick it in the agent user's profile.
- **A shared GPU resource**: add the model resource for the endpoint, then pick it with the harness the user runs in each agent's profile.

---

Previous: [Settings](settings.md) · Next: [Dictation](voice.md) · [Contents](../README.md)
