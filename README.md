# Docker AI

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/Aj7Ay/docker-ai/main/.github/logo-dark.png">
    <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/Aj7Ay/docker-ai/main/.github/se7en-ai.jpeg">
    <img alt="Docker AI Logo" src="https://raw.githubusercontent.com/Aj7Ay/docker-ai/main/.github/se7en-ai.jpeg" width="250">
  </picture>
</p>

<p align="center">
  <strong>An AI-powered CLI for Docker.</strong>
  <br />
  Chat with an AI to generate Docker commands, or use the local learning mode to master Docker concepts offline.
</p>

---

## 🚀 Demo

Watch a quick demonstration of `docker-ai` in action.

<p align="center">
  <img src="https://raw.githubusercontent.com/Aj7Ay/docker-ai/main/.github/demo.gif" alt="Docker AI Demo">
</p>

`docker-ai` is a command-line tool that makes it easier to work with Docker by translating natural language into executable commands. It also features a built-in learning mode to help beginners understand core Docker concepts without an internet connection.

## Features

-   **Interactive Shell**: An intuitive shell for running Docker commands.
-   **AI-Powered Commands**: Generate Docker commands from natural language.
-   **Learning Mode**: Learn Docker concepts offline, with built-in lessons and a local Ollama tutor.
-   **Local or Cloud Models**: Ollama (no key needed), Groq, OpenAI, Gemini, or any OpenAI-compatible server.
-   **Safe by Design**: Model output never reaches a shell. Destructive and dangerous commands need your confirmation.
-   **Context-Aware**: The AI knows about your running containers.
-   **Command History**: Easily access your previously used commands.

## Installation

### Homebrew (macOS)

First, tap the repository:

```sh
brew tap Aj7Ay/homebrew-tap
```

Then, install `docker-ai`:

```sh
brew update
brew install docker-ai
```

### From Source

1.  Clone the repository:
    ```sh
    git clone https://github.com/Aj7Ay/docker-ai.git
    cd docker-ai
    ```
2.  Build the binary:
    ```sh
    go build -o docker-ai ./cmd/docker-ai
    ```
3.  Move the binary to a directory in your `$PATH`:
    ```sh
    sudo mv docker-ai /usr/local/bin/
    ```

## Usage

1.  **Choose a model.** With no setup, `docker-ai` uses a local [Ollama](https://ollama.com) model:

    ```sh
    ollama pull llama3.2
    docker-ai
    ```

    Or set a cloud key. `docker-ai` uses the first one it finds (Groq, OpenAI, Gemini):

    ```sh
    export GROQ_API_KEY="your-groq-api-key"
    docker-ai
    ```

    Choose explicitly with `--llm-provider` and `--model`:

    ```sh
    docker-ai --llm-provider=ollama --model=qwen2.5-coder:7b
    docker-ai --llm-provider=openai --model=gpt-4o
    ```

    See [LLM Providers](docs/llm-providers.md) for defaults, `OLLAMA_HOST` and other OpenAI-compatible servers.

2.  **Ask for what you want:**

    ```
    docker-ai> start nginx on port 8080
    ➜ executing: docker run -d -p 8080:80 nginx
    ```

    Or run one request from a script: `docker-ai -c "list all containers"`.

### Learning Mode

```sh
docker-ai --learn
```

Built-in lessons answer first. Other questions go to a local tutor model through Ollama. Learning mode never runs commands.

### Special Commands

-   `exit` or `quit`: Exit the interactive shell.
-   `reset confirm`: Ask again before destructive commands.

## Security Model

-   The model's answer is parsed into arguments and passed to the `docker` binary directly. No shell is used, so `;`, `|`, `&&`, `$(...)` and redirects are refused.
-   **Destructive** commands (`rm`, `prune`, `stop`, `compose down`, ...) ask first. "Don't ask again" lasts for one session. Scripts need `--yes`.
-   **Dangerous** commands (`--privileged`, host root or Docker socket mounts, `--pid=host`, `--cap-add`, another daemon with `-H`) always need you to type `yes`. Nothing skips this.
-   API keys are never sent over plain `http://` to a non-local host.

See the [CLI Reference](docs/cli-reference.md#safety) for the full rules.

## Configuration

`docker-ai` stores `~/.docker-ai-config.json` and `~/.docker-ai-history`, both readable only by you (`0600`).

## Contributing

Contributions are welcome! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for details.

## License

This project is licensed under the Apache 2.0 License. See the [LICENSE](LICENSE) file for details.