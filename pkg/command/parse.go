// Package command turns LLM text into a docker argv and runs it without a shell.
package command

import (
	"errors"
	"fmt"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

var (
	// ErrNotDocker means the text is a plain command, but not a docker command.
	ErrNotDocker = errors.New("not a docker command")
	// ErrUnsafe means the text uses shell features (pipes, ;, &&, $(), redirects, variables, escapes).
	ErrUnsafe = errors.New("command uses shell features that are not allowed")
)

// Parse accepts exactly one simple command made of plain or quoted words,
// whose first word is "docker". The shell parser is used only to find and
// reject shell features; nothing is ever passed to a shell.
func Parse(line string) ([]string, error) {
	line = strings.TrimSpace(line)
	f, err := syntax.NewParser().Parse(strings.NewReader(line), "")
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnsafe, err)
	}
	if len(f.Stmts) != 1 {
		return nil, ErrUnsafe
	}
	st := f.Stmts[0]
	if st.Background || st.Coprocess || st.Negated || len(st.Redirs) > 0 {
		return nil, ErrUnsafe
	}
	call, ok := st.Cmd.(*syntax.CallExpr)
	if !ok || len(call.Assigns) > 0 || len(call.Args) == 0 {
		return nil, ErrUnsafe
	}
	argv := make([]string, 0, len(call.Args))
	for _, w := range call.Args {
		s, ok := literal(w)
		if !ok {
			return nil, ErrUnsafe
		}
		argv = append(argv, s)
	}
	if argv[0] != "docker" {
		return nil, ErrNotDocker
	}
	return argv, nil
}

// literal returns the text of a word made only of literals and quotes.
// Backslashes are rejected so that we never have to reproduce shell
// escape rules.
func literal(w *syntax.Word) (string, bool) {
	var b strings.Builder
	for _, p := range w.Parts {
		switch x := p.(type) {
		case *syntax.Lit:
			if strings.ContainsRune(x.Value, '\\') {
				return "", false
			}
			b.WriteString(x.Value)
		case *syntax.SglQuoted:
			if x.Dollar {
				return "", false
			}
			b.WriteString(x.Value)
		case *syntax.DblQuoted:
			if x.Dollar {
				return "", false
			}
			for _, q := range x.Parts {
				l, ok := q.(*syntax.Lit)
				if !ok || strings.ContainsRune(l.Value, '\\') {
					return "", false
				}
				b.WriteString(l.Value)
			}
		default:
			return "", false
		}
	}
	return b.String(), true
}
