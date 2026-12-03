package llm

import (
	"strings"
	"testing"
	"time"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestResolveDefaults(t *testing.T) {
	ep, err := Resolve("groq", "", env(map[string]string{"GROQ_API_KEY": "g"}))
	if err != nil || ep.URL != "https://api.groq.com/openai/v1/chat/completions" || ep.APIKey != "g" || ep.Model == "" {
		t.Fatalf("groq: %+v %v", ep, err)
	}
	if ep.Timeout != 60*time.Second {
		t.Fatalf("cloud timeout = %v", ep.Timeout)
	}
	ep, err = Resolve("gemini", "", env(map[string]string{"GEMINI_API_KEY": "k"}))
	if err != nil || !strings.HasPrefix(ep.URL, "https://generativelanguage.googleapis.com/") {
		t.Fatalf("gemini: %+v %v", ep, err)
	}
}

func TestResolveMissingKey(t *testing.T) {
	if _, err := Resolve("openai", "", env(nil)); err == nil || !strings.Contains(err.Error(), "OPENAI_API_KEY") {
		t.Fatalf("want missing key error, got %v", err)
	}
}

func TestResolveCustomURLNoKey(t *testing.T) {
	ep, err := Resolve("openai", "llama3", env(map[string]string{"OPENAI_API_URL": "http://localhost:11434/v1/"}))
	if err != nil {
		t.Fatal(err)
	}
	if ep.URL != "http://localhost:11434/v1/chat/completions" || ep.APIKey != "" || ep.Model != "llama3" {
		t.Fatalf("got %+v", ep)
	}
}

func TestResolveCustomURLNeedsModel(t *testing.T) {
	if _, err := Resolve("openai", "", env(map[string]string{"OPENAI_API_URL": "http://localhost:11434/v1"})); err == nil {
		t.Fatal("custom URL without --model must fail: we cannot guess the server's model name")
	}
}

func TestResolveRefusesKeyOverPlainHTTP(t *testing.T) {
	_, err := Resolve("openai", "m", env(map[string]string{
		"OPENAI_API_URL": "http://10.1.2.3:8000/v1", "OPENAI_API_KEY": "sk-real",
	}))
	if err == nil {
		t.Fatal("must refuse to send a key over http to a non-loopback host")
	}
	if _, err := Resolve("openai", "m", env(map[string]string{
		"OPENAI_API_URL": "http://127.0.0.1:8000/v1", "OPENAI_API_KEY": "sk-local",
	})); err != nil {
		t.Fatalf("loopback http with key is allowed: %v", err)
	}
}

func TestResolveOllama(t *testing.T) {
	cases := map[string]string{
		"":                           "http://127.0.0.1:11434/v1/chat/completions",
		"0.0.0.0:11434":              "http://127.0.0.1:11434/v1/chat/completions",
		"127.0.0.1:9999":             "http://127.0.0.1:9999/v1/chat/completions",
		"http://gpu-box:11434":       "http://gpu-box:11434/v1/chat/completions",
		"http://gpu-box:11434/":      "http://gpu-box:11434/v1/chat/completions",
		"https://ollama.example/v1":  "https://ollama.example/v1/chat/completions",
		"host.docker.internal:11434": "http://host.docker.internal:11434/v1/chat/completions",
	}
	for host, want := range cases {
		ep, err := Resolve("ollama", "", env(map[string]string{"OLLAMA_HOST": host}))
		if err != nil {
			t.Errorf("OLLAMA_HOST=%q: %v", host, err)
			continue
		}
		if ep.URL != want || ep.APIKey != "" || ep.Model != "llama3.2" || ep.Timeout != 5*time.Minute || !ep.Local {
			t.Errorf("OLLAMA_HOST=%q: got %+v, want URL %s", host, ep, want)
		}
	}
	ep, _ := Resolve("ollama", "qwen2.5-coder:7b", env(nil))
	if ep.Model != "qwen2.5-coder:7b" {
		t.Errorf("model override ignored: %+v", ep)
	}
}

func TestAuto(t *testing.T) {
	cases := []struct {
		env  map[string]string
		want string
	}{
		{nil, "ollama"},
		{map[string]string{"GROQ_API_KEY": "g", "OPENAI_API_KEY": "o"}, "groq"},
		{map[string]string{"OPENAI_API_KEY": "o"}, "openai"},
		{map[string]string{"GEMINI_API_KEY": "k"}, "gemini"},
		{map[string]string{"OPENAI_API_URL": "http://localhost:1234/v1"}, "openai"},
	}
	for _, c := range cases {
		if got := Auto(env(c.env)); got != c.want {
			t.Errorf("Auto(%v) = %s, want %s", c.env, got, c.want)
		}
	}
	ep, err := Resolve("auto", "", env(nil))
	if err != nil || ep.Provider != "ollama" {
		t.Fatalf("auto with no keys should resolve to ollama: %+v %v", ep, err)
	}
}

func TestResolveUnknownProvider(t *testing.T) {
	if _, err := Resolve("nope", "", env(nil)); err == nil {
		t.Fatal("want error")
	}
}
