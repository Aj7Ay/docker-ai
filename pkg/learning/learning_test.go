package learning

import (
	"strings"
	"testing"
)

func TestLookupFindsLessons(t *testing.T) {
	for _, q := range []string{"What is a Dockerfile?", "how to install docker", "list containers", "ps"} {
		if _, ok := Lookup(q); !ok {
			t.Errorf("Lookup(%q) found nothing", q)
		}
	}
	c, _ := Lookup("What is a Dockerfile?")
	if !strings.Contains(c, "Dockerfile") {
		t.Errorf("wrong lesson for dockerfile: %.60q", c)
	}
}

func TestLookupWholeWordsOnly(t *testing.T) {
	for _, q := range []string{"what are the steps of a multi-stage build cache", "explain cgroups memory accounting", "perhaps maps"} {
		if c, ok := Lookup(q); ok {
			t.Errorf("Lookup(%q) should miss so the tutor answers, got %.60q", q, c)
		}
	}
}

func TestHandleQueryNotFound(t *testing.T) {
	got, _ := HandleQuery("zzz unknown")
	if got != NotFound {
		t.Errorf("got %q", got)
	}
}
