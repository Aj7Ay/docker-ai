# Installation

You can install `docker-ai` using one of the methods below.

## Homebrew (macOS)

First, tap the repository:

```sh
brew tap Aj7Ay/homebrew-tap
```

Then, install `docker-ai`:

```sh
brew update
brew install docker-ai
```

## Install script (Linux & macOS)

Downloads the latest release for your OS and CPU, checks its SHA-256, and installs it:

```sh
curl -fsSL https://raw.githubusercontent.com/Aj7Ay/docker-ai/main/install.sh | sh
```

Set `VERSION=v0.5.0` to pin a version, or `BINDIR=$HOME/.local/bin` to install without `sudo`.

## Debian/Ubuntu (.deb) and Fedora/RHEL (.rpm)

Download the package for your CPU (`amd64` or `arm64`) from the [Releases page](https://github.com/Aj7Ay/docker-ai/releases), then:

```bash
sudo apt install ./docker-ai_*_linux_amd64.deb     # Debian/Ubuntu
sudo dnf install ./docker-ai_*_linux_amd64.rpm     # Fedora/RHEL
```

## Container image (Docker Hardened Images)

The image is built on [Docker Hardened Images](https://docs.docker.com/dhi/): `dhi.io/golang` to build and `dhi.io/docker` (CLI with buildx, compose and scout, no shell) to run. It runs as the non-root user `65532`, and it is signed with cosign and ships an SBOM and provenance.

The container must reach your Docker daemon through its socket. Because the user is not root, add the socket's group:

```sh
SOCK_GROUP=$(docker run --rm -v /var/run/docker.sock:/s busybox stat -c %g /s)
docker run --rm -it \
  -v /var/run/docker.sock:/var/run/docker.sock --group-add "$SOCK_GROUP" \
  -e GROQ_API_KEY \
  ghcr.io/aj7ay/docker-ai:latest
```

To use Ollama on the host, pass `-e OLLAMA_HOST=host.docker.internal:11434` (Docker Desktop and OrbStack; on Linux also add `--add-host=host.docker.internal:host-gateway`).

!!! warning
    Mounting the Docker socket gives the container root-level control of the host. The image is a convenience, not a sandbox.

Verify the signature:

```sh
cosign verify ghcr.io/aj7ay/docker-ai:latest \
  --certificate-identity-regexp 'https://github.com/Aj7Ay/docker-ai/' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

## From Source

You can also build `docker-ai` from source if you have Go 1.26 or newer.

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