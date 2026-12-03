# Command-Line Reference

## Modes

| Mode | Start | What it does |
|---|---|---|
| Interactive | `docker-ai` | A `docker-ai>` prompt. Each request becomes one Docker command. |
| Single request | `docker-ai -c "list all containers"` | One request, then exit. The exit code is 0 on success. |
| Learning | `docker-ai --learn` (or `DOCKER_AI_MODE=learn`) | Lessons and a local tutor. Never runs commands. |
| Version | `docker-ai version` | Prints the version. |

## Flags

| Flag | Default | Description |
|---|---|---|
| `--llm-provider` | `auto` | `auto`, `ollama`, `groq`, `openai`, `gemini`. See [LLM Providers](llm-providers.md). |
| `--model` | provider default | Model name. Required with `OPENAI_API_URL`. |
| `-c` | | Run one request and exit. |
| `--yes` | `false` | Run **destructive** commands without asking. Never skips **dangerous** commands. |
| `--learn` | `false` | Learning mode. |

## Special commands (interactive mode)

- `exit` or `quit`: leave the shell.
- `reset confirm`: ask again before destructive commands.

## Safety

`docker-ai` never passes model output to a shell. It parses the answer into a list of arguments and runs the `docker` binary directly.

1. **Only plain `docker` commands run.** Pipes (`|`), `;`, `&&`, `||`, redirects, `$(...)`, backticks and variables are refused.
2. **Each command gets a risk level:**

| Level | Examples | What happens |
|---|---|---|
| Safe | `docker ps -a`, `docker logs --tail 20 web`, `docker run -d -p 8080:80 nginx` | Runs. |
| Destructive | `docker rm`, `rmi`, `kill`, `stop`, `system prune`, `volume rm`, `compose down` | Asks `[y]es / [n]o / [d]on't ask again`. "Don't ask again" lasts until the session ends. In scripts (no terminal) it is refused unless you pass `--yes`. |
| Dangerous | `--privileged`, `-v /:/host`, Docker socket mounts, `--pid=host`, `--network=host`, `--cap-add`, `--device`, `-H`/`--context` | You must type `yes`. In scripts it is always refused. No flag or setting skips this. |

## Files

| File | Content | Mode |
|---|---|---|
| `~/.docker-ai-config.json` | Last container name, confirmation preference | `0600` |
| `~/.docker-ai-history` | Prompt history | `0600` |
