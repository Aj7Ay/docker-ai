package policy

// Action is what the CLI does with a classified command.
type Action int

const (
	Run Action = iota
	Ask
	Refuse
)

func (a Action) String() string { return [...]string{"run", "ask", "refuse"}[a] }

// Prefs are the user choices that affect Decide.
type Prefs struct {
	SkipDestructiveConfirm bool // the saved "don't ask again"
	AssumeYes              bool // --yes flag
	Interactive            bool // stdin is a terminal
}

// Decide maps a risk to an action. Dangerous commands always need a person
// at a terminal; no flag or saved preference skips that.
func Decide(a Assessment, p Prefs) Action {
	switch a.Risk {
	case Safe:
		return Run
	case Destructive:
		if p.SkipDestructiveConfirm || p.AssumeYes {
			return Run
		}
		if p.Interactive {
			return Ask
		}
		return Refuse
	default:
		if p.Interactive {
			return Ask
		}
		return Refuse
	}
}
