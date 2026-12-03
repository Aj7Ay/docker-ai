# LLM Providers

`docker-ai` talks to any OpenAI-compatible chat API. Choose one with `--llm-provider`.

| Provider | `--llm-provider` | Key variable | Default model | Endpoint |
|---|---|---|---|---|
| Ollama (local) | `ollama` | none | `llama3.2` | `OLLAMA_HOST` or `http://127.0.0.1:11434/v1` |
| Groq | `groq` | `GROQ_API_KEY` | `llama-3.3-70b-versatile` | `https://api.groq.com/openai/v1` |
| OpenAI | `openai` | `OPENAI_API_KEY` | `gpt-4o-mini` | `OPENAI_API_URL` or `https://api.openai.com/v1` |
| Gemini | `gemini` | `GEMINI_API_KEY` | `gemini-2.5-flash` | `https://generativelanguage.googleapis.com/v1beta/openai` |

Use `--model` to choose a different model from the same provider.

## Automatic choice (default)

The default is `--llm-provider=auto`. It picks the first match in this order:

1. `GROQ_API_KEY` is set → Groq
2. `OPENAI_API_KEY` is set → OpenAI
3. `GEMINI_API_KEY` is set → Gemini
4. `OPENAI_API_URL` is set → your OpenAI-compatible server
5. Nothing is set → local Ollama

So with no keys at all, `docker-ai` uses a local model.

## Ollama (local, offline)

1. Install Ollama from [ollama.com](https://ollama.com), or run it in Docker:

    ```sh
    docker run -d --name ollama -p 127.0.0.1:11434:11434 -v ollama:/root/.ollama ollama/ollama
    ```

2. Pull a model:

    ```sh
    ollama pull llama3.2              # or: docker exec ollama ollama pull llama3.2
    ```

3. Run `docker-ai`:

    ```sh
    docker-ai --llm-provider=ollama
    docker-ai --llm-provider=ollama --model=qwen2.5-coder:7b
    ```

`docker-ai` reads `OLLAMA_HOST` the same way the `ollama` CLI does (`0.0.0.0:11434`, `gpu-box:11434`, `http://gpu-box:11434`).
The first request can be slow while Ollama loads the model, so local requests wait up to 5 minutes. Cloud requests wait up to 60 seconds.

Small models make more mistakes. `docker-ai` checks every command before it runs (see [CLI Reference](cli-reference.md#safety)), but read the command before you confirm it.

## Learning mode uses Ollama

`docker-ai --learn` answers from built-in lessons first. When no lesson matches, it asks a local tutor model through Ollama, so learning stays offline. Learning mode never runs commands.
To use a cloud model as the tutor, pass `--llm-provider` explicitly, for example `docker-ai --learn --llm-provider=groq`.

## Other OpenAI-compatible servers (LM Studio, vLLM, LiteLLM, Docker Model Runner)

```sh
export OPENAI_API_URL=http://localhost:1234/v1
docker-ai --llm-provider=openai --model=<model your server serves>
```

- `--model` is required, because `docker-ai` cannot guess the server's model name.
- `OPENAI_API_KEY` is optional with a custom URL.
- `docker-ai` refuses to send a key over plain `http://` to a host that is not `localhost`. Use `https://`, or unset the key.

## Cloud providers

Get a key, export it, and run `docker-ai`:

- Groq: [console.groq.com/keys](https://console.groq.com/keys) → `export GROQ_API_KEY=...`
- OpenAI: [platform.openai.com/api-keys](https://platform.openai.com/api-keys) → `export OPENAI_API_KEY=...`
- Gemini: [aistudio.google.com/app/apikey](https://aistudio.google.com/app/apikey) → `export GEMINI_API_KEY=...`

Add the `export` line to `~/.zshrc` or `~/.bashrc` to keep it.
