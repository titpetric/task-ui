# Harnesses

An agent user answers threads with a harness: the agent CLI task-ui starts for its runs. Each agent user has a profile that names the harness, the endpoint it talks to, the key the endpoint takes, and a system prompt that says what the user is for.

## The profile

The **Agent** block of `/users/<name>/edit`, for a user with **MCP agent user** and **Run instance Claude when mentioned** checked in Roles. Anybody else reads the sentence that says which two switches make one.

- **Combo**: a saved harness and model resource pair. When set it replaces the harness and endpoint fields below, and its resource supplies the endpoint and key.
- **Harness**: Claude Code, PI, opencode or herdr. The profile records it and the run reads it as `TASK_UI_HARNESS`.
- **Endpoint**: **Instance default** reads the integrations on Settings. **Anthropic**, **OpenRouter** and **OpenAI-compatible** override them for this user's runs.
- **Base URL** and **Model**: empty takes the provider's own address and default.
- **API key**: stored encrypted for the user, in the secret scope `agent:<user id>`, and never shown again. An empty field keeps the key; **Remove the stored key** deletes it.
- **System prompt**: a markdown field, drawn with the same editor as a prompt. It is appended to the system prompt of every run the agent answers, after the instance's instructions. Write the area of responsibility, the purpose, and how the agent reads a request: what it owns, what it should do on its own, and what it should ask about.

## The default agent

**Default agent**, the checkbox beside **Run instance Claude when mentioned** in Roles, marks the agent a prompt starts as when it names none. One user holds it at a time: checking it clears the other. Without one, the first agent by name is the default. The agent picker on a prompt opens on the default.

## Model resources and combos

A model resource names an endpoint once: `name`, `provider` (`anthropic`, `openrouter`, `openai` or `openapi`), `base_url`, `model` and whether it is the default resource. Its API key is stored encrypted in the secret scope `model:<id>`, set with `api_key` or removed with `clear_key`; the API only reports `has_key`. `GET /api/model-resources/{id}/models` asks a saved resource's endpoint for its models. The Model field on the resource form searches that list: **Find models** posts `{id?, provider, base_url, api_key?, clear_key?}` to `POST /api/model-resources/probe`, where a blank key on an existing resource uses the stored one, and either endpoint answers `{models: [{id, name, context_length, owned_by}]}`.

A combo pairs a `harness` with one `model_id` and can be the default combo. `GET` and `POST /api/model-resources`, `GET`, `PUT` and `DELETE /api/model-resources/{id}`, and the same set under `/api/harness-models` manage them; writes take `integration/edit`, reads take `integration/view`. A resource named by a combo and a combo named by a profile cannot be deleted.

A profile that names a `combo_id` resolves its harness and endpoint from the combo's resource and reads the key from `model:<resource id>`. The Combo field on `/users/<name>/edit` selects one; with no combo the profile's own harness, provider, base URL, model and user key apply.

## Harness definitions

**Settings → Harnesses** manages the CLIs task-ui can run. A definition has an ID (`claude`, `opencode`, `pi`, `herdr` or a new slug), display name, executable command, argument template and optional install command.

- **Command** is looked up on the run's `PATH`.
- **Arguments** are a comma-separated list. Placeholders: `{prompt}` for the task, `{system}` for system instructions, `{model}` for the configured model, `{dir}` for the working directory. Without `{prompt}`, the task is sent to stdin.
- **Install** is an optional shell command run by the **Install** action on the Harnesses page, as the task-ui process. **Add harness** defines a new CLI and **Edit** changes its command, arguments or install step.

Claude live threads use Claude Code's stream-json protocol; other harnesses run a one-shot turn for a prompt or note and return stdout as the answer.

## The proxy

When a user profile has a model resource or endpoint configured, task-ui keeps the remote key out of the harness. Claude gets `ANTHROPIC_BASE_URL` and OpenAI-compatible harnesses get `OPENAI_BASE_URL` pointing at the task-ui agent proxy, with the run token as their API key.

- `POST /api/agent/anthropic/v1/messages` proxies Anthropic-format requests.
- `POST /api/agent/openai/v1/chat/completions` proxies OpenAI-compatible requests.
- `GET /api/agent/openai/v1/models` and `GET /api/agent/anthropic/v1/models` return only the configured model.

The proxy accepts the agent's MCP or run token, resolves the user's configured `[harness, model]` profile, injects the true stored remote key and forces the configured model. A request naming another model is rejected with `403`, so a harness cannot switch to a different endpoint or a more expensive model.

## Endpoints

A profile with a provider overrides the instance integrations for that user's runs. Through the proxy the configured base URL, model and key stay server-side; the run only sees the task-ui proxy address and the run token. An **OpenAI-compatible** endpoint without a key gets `local`, which a server that takes none accepts.

The instance-wide **Local model** integration on Settings does the same for every run, and is the one to set up when the whole instance talks to a model on this machine or the LAN. A per-user profile decides for that user.

## Choosing

- **Claude Code with the instance's token**: harness Claude Code, endpoint Instance default.
- **OpenRouter for one agent**: add a model resource with provider OpenRouter, your key and the model found with **Find models**; add a combo pairing Claude Code (or opencode, PI, herdr) with it; select the combo on the agent user's profile.
- **A local model for one agent**: add a model resource with provider OpenAI-compatible or OpenAPI, the server's address with its path, such as `http://127.0.0.1:8080/v1`, the model, and no key.
- **A shared GPU resource**: add the model resource for the endpoint, add a combo for each harness you want to pair with it, then select the combo in each agent's profile.

---

Previous: [Settings](settings.md) · Next: [Dictation](voice.md) · [Contents](../README.md)
