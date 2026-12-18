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

## Endpoints

A profile with a provider overrides the instance integrations for that user's runs:

- **Base URL** reaches the run as `ANTHROPIC_BASE_URL`.
- **Model** reaches it as `ANTHROPIC_MODEL`.
- **API key** reaches it as `ANTHROPIC_AUTH_TOKEN`, and the Claude Code OAuth token is cleared, so the two sign-ins never compete.
- An **OpenAI-compatible** endpoint without a key gets `local`, which a server that takes none accepts.

The instance-wide **Local model** integration on Settings does the same for every run, and is the one to set up when the whole instance talks to a model on this machine or the LAN. A per-user profile decides for that user.

## The harnesses

| Harness     | Binary     | Status                                                                 |
|-------------|------------|------------------------------------------------------------------------|
| Claude Code | `claude`   | Installed in the image; the one this release executes.                 |
| PI          | `pi`       | Install from its upstream project; put the binary on `PATH`.           |
| opencode    | `opencode` | Install from its upstream project; put the binary on `PATH`.           |
| herdr       | `herdr`    | Install from its upstream project; put the binary on `PATH`.           |

task-ui does not download a harness, and it does not bundle one but Claude Code. Install the harness from its upstream project into the image or on the host, so the task-ui process finds it on `PATH`.

This release executes a thread with Claude Code. The profile records the harness an agent user runs and passes it to the run as `TASK_UI_HARNESS`; the adapter that starts PI, opencode or herdr is not part of this release. A run whose harness is not Claude Code still starts Claude Code today.

## Choosing

- **Claude Code with the instance's token**: harness Claude Code, endpoint Instance default.
- **OpenRouter for one agent**: harness Claude Code, endpoint OpenRouter, the base URL `https://openrouter.ai/api`, the model, and the key.
- **A local model for one agent**: harness Claude Code, endpoint OpenAI-compatible, the server's address with its path, such as `http://127.0.0.1:8080/v1`, the model, and no key.
- **A shared GPU resource**: a model resource for the endpoint, then a combo that pairs it with Claude Code, then select the combo in each agent's profile.

---

Previous: [Settings](settings.md) · Next: [Dictation](voice.md) · [Contents](../README.md)
