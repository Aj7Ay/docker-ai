// Package llm talks to any OpenAI-compatible chat API: Groq, OpenAI,
// Gemini (through its OpenAI-compatible endpoint) and local Ollama.
package llm

import (
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"
)

type provider struct {
	BaseURL      string
	KeyEnv       string // "" means no key is used
	URLEnv       string // optional override, e.g. OPENAI_API_URL or OLLAMA_HOST
	DefaultModel string
	Local        bool
}

// Default models are plain constants on purpose: check them when you release.
var providers = map[string]provider{
	"groq":   {BaseURL: "https://api.groq.com/openai/v1", KeyEnv: "GROQ_API_KEY", DefaultModel: "llama-3.3-70b-versatile"},
	"openai": {BaseURL: "https://api.openai.com/v1", KeyEnv: "OPENAI_API_KEY", URLEnv: "OPENAI_API_URL", DefaultModel: "gpt-4o-mini"},
	"gemini": {BaseURL: "https://generativelanguage.googleapis.com/v1beta/openai", KeyEnv: "GEMINI_API_KEY", DefaultModel: "gemini-2.5-flash"},
	"ollama": {BaseURL: "http://127.0.0.1:11434/v1", URLEnv: "OLLAMA_HOST", DefaultModel: "llama3.2", Local: true},
}

const (
	cloudTimeout = 60 * time.Second
	localTimeout = 5 * time.Minute // first request loads the model into memory
)

// Endpoint is everything the client needs for one request.
type Endpoint struct {
	Provider string
	URL      string // full chat completions URL
	APIKey   string
	Model    string
	Timeout  time.Duration
	Local    bool // a self-hosted server: Ollama, or a custom OPENAI_API_URL
}

// Auto picks a provider from the environment: the first cloud provider with
// a key, then a custom OpenAI-compatible URL, then local Ollama.
func Auto(getenv func(string) string) string {
	for _, name := range []string{"groq", "openai", "gemini"} {
		if getenv(providers[name].KeyEnv) != "" {
			return name
		}
	}
	if getenv("OPENAI_API_URL") != "" {
		return "openai"
	}
	return "ollama"
}

// Resolve picks URL, key, model and timeout. name "auto" calls Auto;
// model "" means the provider default.
func Resolve(name, model string, getenv func(string) string) (Endpoint, error) {
	if name == "auto" || name == "" {
		name = Auto(getenv)
	}
	p, ok := providers[name]
	if !ok {
		return Endpoint{}, fmt.Errorf("unsupported LLM provider %q (use auto, groq, openai, gemini or ollama)", name)
	}
	var key string
	if p.KeyEnv != "" {
		key = getenv(p.KeyEnv)
	}
	ep := Endpoint{Provider: name, APIKey: key, Model: model, Timeout: cloudTimeout, Local: p.Local}
	base := p.BaseURL

	override := ""
	if p.URLEnv != "" {
		override = strings.TrimSpace(getenv(p.URLEnv))
	}

	switch {
	case name == "ollama":
		if override != "" {
			var err error
			if base, err = ollamaBase(override); err != nil {
				return Endpoint{}, err
			}
		}
	case override != "":
		base = strings.TrimRight(override, "/")
		u, err := url.Parse(base)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return Endpoint{}, fmt.Errorf("%s is not a valid http(s) URL: %q", p.URLEnv, override)
		}
		if u.Scheme == "http" && key != "" && !isLoopback(u.Hostname()) {
			return Endpoint{}, fmt.Errorf("refusing to send %s over plain http to %s; use https or unset the key", p.KeyEnv, u.Host)
		}
		if model == "" {
			return Endpoint{}, fmt.Errorf("%s is set: pass --model with the model name your server serves", p.URLEnv)
		}
		ep.Local = true
	default:
		if key == "" {
			return Endpoint{}, fmt.Errorf("%s not set (or use --llm-provider=ollama for a local model)", p.KeyEnv)
		}
	}

	if ep.Model == "" {
		ep.Model = p.DefaultModel
	}
	if ep.Local {
		ep.Timeout = localTimeout
	}
	ep.URL = base + "/chat/completions"
	return ep, nil
}

// ollamaBase turns OLLAMA_HOST ("0.0.0.0:11434", "http://box:11434", ...)
// into the OpenAI-compatible base URL, the same way the ollama CLI reads it.
func ollamaBase(host string) (string, error) {
	if !strings.Contains(host, "://") {
		host = "http://" + host
	}
	u, err := url.Parse(host)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("OLLAMA_HOST is not a valid host: %q", host)
	}
	if u.Hostname() == "0.0.0.0" {
		port := u.Port()
		if port == "" {
			port = "11434"
		}
		u.Host = net.JoinHostPort("127.0.0.1", port)
	}
	if u.Port() == "" && u.Scheme == "http" {
		u.Host = net.JoinHostPort(u.Hostname(), "11434")
	}
	u.Path = strings.TrimRight(u.Path, "/")
	if u.Path == "" {
		u.Path = "/v1"
	}
	return u.String(), nil
}

func isLoopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
