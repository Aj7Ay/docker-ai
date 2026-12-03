// Package policy decides how risky a docker argv is.
package policy

import "strings"

// Risk is how much harm a command can do.
type Risk int

const (
	// Safe commands read state or create resources.
	Safe Risk = iota
	// Destructive commands remove or stop resources.
	Destructive
	// Dangerous commands give a container host access or target another daemon.
	Dangerous
)

func (r Risk) String() string {
	return [...]string{"safe", "destructive", "dangerous"}[r]
}

// Assessment is the highest risk found, with one reason per finding.
type Assessment struct {
	Risk    Risk
	Reasons []string
}

func (a *Assessment) raise(r Risk, reason string) {
	if r > a.Risk {
		a.Risk = r
	}
	a.Reasons = append(a.Reasons, reason)
}

var destructiveTop = map[string]bool{"rm": true, "rmi": true, "kill": true, "stop": true}

var destructiveSub = map[string]bool{
	"rm": true, "remove": true, "prune": true, "kill": true, "stop": true, "down": true,
}

var sensitiveHostPaths = []string{"/etc", "/root", "/var/run", "/run", "/proc", "/sys", "/boot", "/dev", "/var/lib/docker"}

// Classify returns the highest risk found in argv (argv[0] is "docker").
func Classify(argv []string) Assessment {
	var a Assessment
	if len(argv) < 2 {
		return a
	}
	args := argv[1:]

	// Global flags before the subcommand. -H/--host/--context target another daemon.
	i := 0
	for i < len(args) && strings.HasPrefix(args[i], "-") {
		name, _, hasVal := strings.Cut(args[i], "=")
		switch name {
		case "-H", "--host", "--context", "-c":
			a.raise(Dangerous, "targets another Docker daemon ("+args[i]+")")
		}
		i++
		if !hasVal && takesValue(name) && i < len(args) {
			i++
		}
	}
	rest := args[i:]

	if len(rest) > 0 && destructiveTop[rest[0]] {
		a.raise(Destructive, "removes or stops resources: docker "+rest[0])
	}
	if len(rest) > 1 && !strings.HasPrefix(rest[1], "-") && destructiveSub[rest[1]] {
		a.raise(Destructive, "removes or stops resources: docker "+rest[0]+" "+rest[1])
	}

	for j := 0; j < len(rest); j++ {
		name, val, hasVal := strings.Cut(rest[j], "=")
		if !hasVal && j+1 < len(rest) {
			val = rest[j+1]
		}
		switch name {
		case "--privileged":
			a.raise(Dangerous, "--privileged gives the container full host access")
		case "--pid", "--network", "--net", "--ipc", "--uts", "--userns":
			if val == "host" {
				a.raise(Dangerous, name+"=host shares a host namespace")
			}
		case "--cap-add":
			a.raise(Dangerous, "--cap-add "+val+" adds kernel capabilities")
		case "--security-opt":
			if strings.Contains(val, "unconfined") {
				a.raise(Dangerous, "--security-opt "+val+" turns off a security profile")
			}
		case "--device":
			a.raise(Dangerous, "--device "+val+" gives access to a host device")
		case "-v", "--volume":
			src, _, _ := strings.Cut(val, ":")
			if r := hostPathReason(src); r != "" {
				a.raise(Dangerous, r)
			}
		case "--mount":
			for _, kv := range strings.Split(val, ",") {
				k, v, _ := strings.Cut(kv, "=")
				if k == "source" || k == "src" {
					if r := hostPathReason(v); r != "" {
						a.raise(Dangerous, r)
					}
				}
			}
		}
	}
	return a
}

func hostPathReason(src string) string {
	if src == "/" {
		return "mounts the host root filesystem"
	}
	if strings.Contains(src, "docker.sock") {
		return "mounts the Docker socket (root on the host)"
	}
	for _, p := range sensitiveHostPaths {
		if src == p || strings.HasPrefix(src, p+"/") {
			return "mounts sensitive host path " + src
		}
	}
	return ""
}

func takesValue(flag string) bool {
	switch flag {
	case "-H", "--host", "--context", "-c", "--config", "-l", "--log-level", "--tlscacert", "--tlscert", "--tlskey":
		return true
	}
	return false
}
