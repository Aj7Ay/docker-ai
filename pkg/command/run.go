package command

import (
	"context"
	"io"
	"os/exec"
)

// Run executes argv directly. argv[0] must be "docker". No shell is involved.
func Run(ctx context.Context, argv []string, stdin io.Reader, stdout, stderr io.Writer) error {
	if len(argv) == 0 || argv[0] != "docker" {
		return ErrNotDocker
	}
	cmd := exec.CommandContext(ctx, "docker", argv[1:]...) // #nosec G204 -- argv validated by Parse and policy
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, stdout, stderr
	return cmd.Run()
}
