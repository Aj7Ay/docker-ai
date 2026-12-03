package policy

import "testing"

func TestDecide(t *testing.T) {
	safe := Assessment{Risk: Safe}
	destr := Assessment{Risk: Destructive, Reasons: []string{"x"}}
	dang := Assessment{Risk: Dangerous, Reasons: []string{"x"}}
	tty := Prefs{Interactive: true}
	pipe := Prefs{Interactive: false}

	cases := []struct {
		name string
		a    Assessment
		p    Prefs
		want Action
	}{
		{"safe tty", safe, tty, Run},
		{"safe pipe", safe, pipe, Run},
		{"destructive tty asks", destr, tty, Ask},
		{"destructive skip runs", destr, Prefs{Interactive: true, SkipDestructiveConfirm: true}, Run},
		{"destructive pipe refuses", destr, pipe, Refuse},
		{"destructive pipe --yes runs", destr, Prefs{AssumeYes: true}, Run},
		{"dangerous tty asks even with skip", dang, Prefs{Interactive: true, SkipDestructiveConfirm: true}, Ask},
		{"dangerous tty asks even with yes", dang, Prefs{Interactive: true, AssumeYes: true}, Ask},
		{"dangerous pipe refuses even with yes", dang, Prefs{AssumeYes: true}, Refuse},
	}
	for _, c := range cases {
		if got := Decide(c.a, c.p); got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}
