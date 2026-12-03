package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"

	"docker-ai/pkg/command"
	"docker-ai/pkg/config"
	"docker-ai/pkg/learning"
	"docker-ai/pkg/llm"
	"docker-ai/pkg/policy"

	"github.com/peterh/liner"
	"golang.org/x/term"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "version" || os.Args[1] == "--version") {
		fmt.Println("docker-ai", version)
		return
	}

	provider := flag.String("llm-provider", "auto", "LLM provider: auto, groq, openai, gemini, ollama")
	model := flag.String("model", "", "model name (default: the provider's default; required with OPENAI_API_URL)")
	single := flag.String("c", "", "run one request and exit")
	yes := flag.Bool("yes", false, "run destructive commands without asking (never skips dangerous ones)")
	learn := flag.Bool("learn", os.Getenv("DOCKER_AI_MODE") == "learn", "learning mode: built-in lessons plus a local tutor model; never runs commands")
	flag.Parse()

	client := llm.NewClient()

	if *learn {
		runLearningMode(client, tutorEndpoint(client, *provider, *model, flagSet("llm-provider")))
		return
	}

	ep, err := llm.Resolve(*provider, *model, os.Getenv)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(2)
	}
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Warning: could not load config:", err)
	}
	app := &App{cfg: &cfg, ep: ep, llm: client, assumeYes: *yes}
	if *single != "" {
		os.Exit(app.Handle(*single))
	}
	app.REPL()
}

func flagSet(name string) bool {
	set := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == name {
			set = true
		}
	})
	return set
}

// ---------- learning mode ----------

// tutorEndpoint picks the model for learning mode. Unless the user chose a
// provider, it uses local Ollama so that learning stays offline. It returns
// nil when no model server answers; then only built-in lessons are used.
func tutorEndpoint(client *llm.Client, provider, model string, providerChosen bool) *llm.Endpoint {
	if !providerChosen {
		provider = "ollama"
	}
	ep, err := llm.Resolve(provider, model, os.Getenv)
	if err != nil {
		fmt.Println("Tutor off:", err)
		return nil
	}
	if err := client.Ping(context.Background(), ep); err != nil {
		if ep.Provider == "ollama" {
			fmt.Printf("Tutor off: Ollama is not running at %s.\n", strings.TrimSuffix(ep.URL, "/chat/completions"))
			fmt.Printf("  To turn it on: install Ollama (https://ollama.com), run `ollama pull %s`, then start docker-ai again.\n", ep.Model)
		} else {
			fmt.Printf("Tutor off: %s did not answer: %v\n", ep.Provider, err)
		}
		return nil
	}
	return &ep
}

func runLearningMode(client *llm.Client, tutor *llm.Endpoint) {
	fmt.Println("Docker AI Learning Mode. Ask me questions about Docker! Type 'exit' to leave.")
	if tutor != nil {
		fmt.Printf("Tutor: %s via %s answers questions that the built-in lessons do not cover.\n", tutor.Model, tutor.Provider)
	}
	line := liner.NewLiner()
	defer line.Close()
	line.SetCtrlCAborts(true)

	for {
		input, err := line.Prompt("learn-ai> ")
		if err != nil {
			if !errors.Is(err, io.EOF) && !errors.Is(err, liner.ErrPromptAborted) {
				fmt.Printf("Error reading input: %v\n", err)
			}
			return
		}
		input = strings.TrimSpace(input)
		if input == "exit" || input == "quit" {
			return
		}
		if input == "" {
			continue
		}
		line.AppendHistory(input)

		if lesson, ok := learning.Lookup(input); ok {
			fmt.Println(lesson)
			continue
		}
		if tutor == nil {
			fmt.Println(learning.NotFound)
			continue
		}
		fmt.Println("(asking the tutor…)")
		ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
		answer, err := client.Chat(ctx, *tutor, learning.TutorPrompt, input)
		cancel()
		if err != nil {
			fmt.Println("Tutor error:", err)
			continue
		}
		fmt.Println(answer)
	}
}

// ---------- AI mode ----------

// App holds the state of one AI-mode session.
type App struct {
	cfg       *config.Config
	ep        llm.Endpoint
	llm       *llm.Client
	assumeYes bool
}

func (a *App) save() {
	if err := config.SaveConfig(*a.cfg); err != nil {
		fmt.Fprintln(os.Stderr, "Failed to save configuration:", err)
	}
}

// REPL runs the interactive shell.
func (a *App) REPL() {
	fmt.Printf("Docker AI interactive shell (%s, %s). Type 'exit' or 'quit' to leave.\n", a.ep.Provider, a.ep.Model)

	historyFile := filepath.Join(os.Getenv("HOME"), ".docker-ai-history")
	newLiner := func() *liner.State {
		l := liner.NewLiner()
		l.SetCtrlCAborts(true)
		if f, err := os.Open(historyFile); err == nil {
			_, _ = l.ReadHistory(f)
			_ = f.Close()
		}
		return l
	}
	line := newLiner()

	for {
		input, err := line.Prompt("docker-ai> ")
		if err != nil {
			if !errors.Is(err, io.EOF) && !errors.Is(err, liner.ErrPromptAborted) {
				fmt.Printf("Error reading input: %v\n", err)
			}
			break
		}
		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}
		line.AppendHistory(input)
		if input == "exit" || input == "quit" {
			break
		}

		// Give the terminal back to the docker command, then take it again.
		writeHistory(line, historyFile)
		_ = line.Close()
		a.Handle(input)
		stty := exec.Command("stty", "-raw", "echo")
		stty.Stdin = os.Stdin
		_ = stty.Run()
		line = newLiner()
	}

	writeHistory(line, historyFile)
	_ = line.Close()

	// "Don't ask again" lasts for one session only.
	if a.cfg.SkipCleanupWarning {
		a.cfg.SkipCleanupWarning = false
		fmt.Println("Cleanup confirmation has been reset for the next session.")
	}
	a.save()
}

func writeHistory(line *liner.State, path string) {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Failed to save history:", err)
		return
	}
	defer f.Close()
	_ = f.Chmod(0o600)
	_, _ = line.WriteHistory(f)
}

// Handle turns one request into a docker command and runs it after the
// risk checks. It returns a process exit code.
func (a *App) Handle(input string) int {
	if input == "reset confirm" {
		a.cfg.SkipCleanupWarning = false
		a.save()
		fmt.Println("Cleanup confirmation has been reset. You will be prompted before cleanup commands are run.")
		return 0
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	answer, err := a.llm.Complete(ctx, a.ep, llm.SystemPrompt, a.buildPrompt(ctx, input))
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		return 1
	}

	// Text that does not start with "docker " is a clarifying question or a
	// hint (for example the Scout install line, which contains "| sh").
	// Print it; never run it.
	if !strings.HasPrefix(answer, "docker ") {
		fmt.Println(answer)
		return 0
	}
	argv, err := command.Parse(answer)
	if err != nil {
		fmt.Printf("Refused: the model returned shell syntax, which docker-ai does not run:\n  %s\n", answer)
		return 1
	}

	risk := policy.Classify(argv)
	switch policy.Decide(risk, policy.Prefs{
		SkipDestructiveConfirm: a.cfg.SkipCleanupWarning,
		AssumeYes:              a.assumeYes,
		Interactive:            term.IsTerminal(int(os.Stdin.Fd())),
	}) {
	case policy.Refuse:
		fmt.Printf("Refused (%s command, and there is no terminal to confirm): %s\n", risk.Risk, answer)
		for _, r := range risk.Reasons {
			fmt.Println("  -", r)
		}
		if risk.Risk == policy.Destructive {
			fmt.Println("Use --yes to allow destructive commands in scripts.")
		}
		return 1
	case policy.Ask:
		if !a.confirm(answer, risk) {
			fmt.Println("Execution cancelled.")
			return 1
		}
	}

	fmt.Printf("➜ executing: %s\n", answer)
	var stderrBuf bytes.Buffer
	err = command.Run(ctx, argv, os.Stdin, os.Stdout, io.MultiWriter(os.Stderr, &stderrBuf))
	if err != nil {
		printHints(answer, stderrBuf.String())
		fmt.Printf("\nCommand finished with error: %v\n", err)
		return 1
	}
	if len(argv) > 1 && argv[1] == "run" {
		a.rememberLastContainer(ctx)
	}
	return 0
}

func (a *App) confirm(cmd string, risk policy.Assessment) bool {
	fmt.Printf("WARNING: this is a %s command:\n  %s\n", risk.Risk, cmd)
	for _, r := range risk.Reasons {
		fmt.Println("  -", r)
	}
	in := bufio.NewReader(os.Stdin)
	if risk.Risk == policy.Dangerous {
		fmt.Print("Type 'yes' to run it: ")
		ans, _ := in.ReadString('\n')
		return strings.TrimSpace(ans) == "yes"
	}
	fmt.Print("Run it? [y]es, [n]o, [d]on't ask again this session for destructive commands: ")
	ans, _ := in.ReadString('\n')
	switch strings.ToLower(strings.TrimSpace(ans)) {
	case "y", "yes":
		return true
	case "d", "dont", "don't ask again":
		a.cfg.SkipCleanupWarning = true
		a.save()
		return true
	}
	return false
}

func (a *App) buildPrompt(ctx context.Context, input string) string {
	if strings.Contains(input, "that container") && a.cfg.LastContainerName != "" {
		input = strings.ReplaceAll(input, "that container", a.cfg.LastContainerName)
	}
	prompt := input
	out, err := exec.CommandContext(ctx, "docker", "ps", "-a", "--format", "{{.Names}} ({{.Status}})").Output()
	if err == nil && len(bytes.TrimSpace(out)) > 0 {
		list := strings.ReplaceAll(strings.TrimSpace(string(out)), "\n", ", ")
		prompt = fmt.Sprintf("The user wants to perform a Docker command. Here is a list of all containers (running and stopped): %s.\n\nUser's request: %s", list, input)
	}
	if !strings.Contains(input, "model") {
		prompt += "\n\nNote: The 'docker model' command is not available on this system."
	}
	return prompt
}

func (a *App) rememberLastContainer(ctx context.Context) {
	id, err := exec.CommandContext(ctx, "docker", "ps", "-l", "-q").Output()
	if err != nil || len(bytes.TrimSpace(id)) == 0 {
		return
	}
	name, err := exec.CommandContext(ctx, "docker", "inspect", "--format", "{{.Name}}", strings.TrimSpace(string(id))).Output()
	if err == nil {
		a.cfg.LastContainerName = strings.TrimPrefix(strings.TrimSpace(string(name)), "/")
		a.save()
		fmt.Printf("\nContainer '%s' started.\n", a.cfg.LastContainerName)
	}
	if out, err := exec.CommandContext(ctx, "docker", "ps", "--format", "table {{.Names}}\t{{.Status}}\t{{.Ports}}").Output(); err == nil {
		fmt.Println("\nCurrently running containers:")
		fmt.Print(string(out))
	}
}

func printHints(cmd, stderr string) {
	if strings.Contains(cmd, "docker model") && strings.Contains(stderr, "is not a docker command") {
		fmt.Println("\nError: The 'docker model' command is not available.")
		fmt.Println("Install the Docker Model Runner plugin, for example: sudo apt-get update && sudo apt-get install docker-model-plugin")
	}
	if strings.Contains(stderr, "New version") && strings.Contains(stderr, "available") {
		fmt.Println("\nHint: A new version of Docker Scout is available.")
		fmt.Println("To update it, run: curl -sSfL https://raw.githubusercontent.com/docker/scout-cli/main/install.sh | sh -s --")
	}
}
