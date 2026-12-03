package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCompleteSendsAuthOnlyWithKey(t *testing.T) {
	var gotAuth []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = append(gotAuth, r.Header.Get("Authorization"))
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["model"] != "m" {
			t.Errorf("model = %v", body["model"])
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"` + "```bash\\ndocker ps\\n```" + `"}}]}`))
	}))
	defer srv.Close()

	c := NewClient()
	out, err := c.Complete(context.Background(), Endpoint{URL: srv.URL, APIKey: "k", Model: "m"}, "sys", "hi")
	if err != nil || out != "docker ps" {
		t.Fatalf("out=%q err=%v", out, err)
	}
	raw, _ := c.Chat(context.Background(), Endpoint{URL: srv.URL, Model: "m"}, "sys", "hi")
	if !strings.Contains(raw, "```bash") {
		t.Fatalf("Chat must keep markdown, got %q", raw)
	}
	if gotAuth[0] != "Bearer k" || gotAuth[1] != "" {
		t.Fatalf("auth headers = %q", gotAuth)
	}
}

func TestCompleteErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "bad key", http.StatusUnauthorized)
	}))
	defer srv.Close()
	if _, err := NewClient().Complete(context.Background(), Endpoint{URL: srv.URL, Model: "m"}, "s", "u"); err == nil {
		t.Fatal("want error")
	}
}

func TestOllamaModelMissingHint(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":{"message":"model \"llama3.2\" not found, try pulling it first"}}`))
	}))
	defer srv.Close()
	_, err := NewClient().Complete(context.Background(), Endpoint{URL: srv.URL, Model: "llama3.2", Local: true}, "s", "u")
	if err == nil || !strings.Contains(err.Error(), "ollama pull llama3.2") {
		t.Fatalf("want pull hint, got %v", err)
	}
}

func TestOllamaNotRunningHint(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	url := srv.URL
	srv.Close() // nothing listens on this port now
	_, err := NewClient().Complete(context.Background(), Endpoint{URL: url + "/v1/chat/completions", Model: "m", Local: true}, "s", "u")
	if err == nil || !strings.Contains(err.Error(), "ollama serve") {
		t.Fatalf("want start hint, got %v", err)
	}
}

func TestCompleteTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
	}))
	defer srv.Close()
	_, err := NewClient().Complete(context.Background(), Endpoint{URL: srv.URL, Model: "m", Timeout: 50 * time.Millisecond}, "s", "u")
	if err == nil {
		t.Fatal("want timeout error")
	}
}

func TestPing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"data":[]}`))
	}))
	defer srv.Close()
	c := NewClient()
	if err := c.Ping(context.Background(), Endpoint{URL: srv.URL + "/v1/chat/completions"}); err != nil {
		t.Fatalf("ping: %v", err)
	}
	srv.Close()
	if err := c.Ping(context.Background(), Endpoint{URL: srv.URL + "/v1/chat/completions"}); err == nil {
		t.Fatal("ping to closed server must fail")
	}
}

func TestCleanResponse(t *testing.T) {
	cases := map[string]string{
		"docker ps":                 "docker ps",
		"```bash\ndocker ps\n```":   "docker ps",
		"```sh\ndocker images\n```": "docker images",
		"`docker ps -a`":            "docker ps -a",
		"  docker ps  \n":           "docker ps",
	}
	for in, want := range cases {
		if got := CleanResponse(in); got != want {
			t.Errorf("CleanResponse(%q) = %q, want %q", in, got, want)
		}
	}
}
