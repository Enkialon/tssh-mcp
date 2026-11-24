// Package policy implements a defense-in-depth command guard. It is NOT a
// sandbox: an adversarial command can always evade a text denylist. The real
// approval boundary is the AI client's tool-permission UI plus the host
// allowlist enforced in the tssh package.
package policy

import (
	"fmt"
	"path"
	"regexp"
	"strings"

	"tssh-mcp/internal/config"
)

type Decision struct {
	Allowed bool
	Rule    string
	Reason  string
}

type Policy struct {
	mode           config.Mode
	allowDangerous bool
}

func New(cfg *config.Config) *Policy {
	return &Policy{mode: cfg.Mode, allowDangerous: cfg.AllowDangerous}
}

func (p *Policy) Mode() config.Mode { return p.mode }

// CheckCommand decides whether a remote command may run.
func (p *Policy) CheckCommand(command string) Decision {
	command = strings.TrimSpace(command)
	if command == "" {
		return Decision{Rule: "empty-command", Reason: "command is empty"}
	}

	if p.mode == config.ModeReadOnly {
		return checkReadOnly(command)
	}
	if p.mode == config.ModeFull || p.allowDangerous {
		return Decision{Allowed: true}
	}

	for _, r := range dangerousRules {
		if r.re.MatchString(command) {
			return Decision{
				Rule:   r.name,
				Reason: "command matches the destructive-command denylist (" + r.name + ")",
			}
		}
	}
	return Decision{Allowed: true}
}

type rule struct {
	name string
	re   *regexp.Regexp
}

// dangerousRules is intentionally conservative and matches clearly destructive
// operations. False positives are acceptable: the user can use ModeFull or
// TSSH_MCP_ALLOW_DANGEROUS=1 when they really need the command.
var dangerousRules = []rule{
	{"rm-recursive", regexp.MustCompile(`(?i)\brm\s+(-[a-z]*[rf][a-z]*\s+|--recursive\b|--force\b)`)},
	{"mkfs", regexp.MustCompile(`(?i)\bmkfs(\.[a-z0-9]+)?\b`)},
	{"dd-to-device", regexp.MustCompile(`(?i)\bdd\b[^\n]*\bof=/dev/`)},
	{"shutdown", regexp.MustCompile(`(?i)\b(shutdown|reboot|poweroff|halt)\b`)},
	{"init-runlevel", regexp.MustCompile(`(?i)\binit\s+[06]\b`)},
	{"chmod-root", regexp.MustCompile(`(?i)\bchmod\s+-[a-z]*R[a-z]*\s+777\s+/`)},
	{"chown-root", regexp.MustCompile(`(?i)\bchown\s+-[a-z]*R[a-z]*\s+\S+\s+/(\s|$)`)},
	{"write-block-device", regexp.MustCompile(`(?i)>\s*/dev/(sd|nvme|hd|vd|xvd)`)},
	{"service-stop", regexp.MustCompile(`(?i)\b(systemctl|service)\s+(stop|disable|mask|kill)\b`)},
	{"kill-all", regexp.MustCompile(`(?i)\bkill(all)?\s+-9\s+-1\b`)},
	{"truncate-root", regexp.MustCompile(`(?i)\btruncate\s+-s\s*0\s+/`)},
	{"firewall-flush", regexp.MustCompile(`(?i)\b(iptables|nft)\s+-(F|flush)\b`)},
	{"ufw-disable", regexp.MustCompile(`(?i)\bufw\s+(disable|reset)\b`)},
	{"user-management", regexp.MustCompile(`(?i)\b(userdel|groupdel|passwd)\b`)},
	{"container-remove", regexp.MustCompile(`(?i)\b(docker|podman)\s+(rm|rmi|system\s+prune|volume\s+rm|network\s+rm)\b`)},
	{"kubectl-delete", regexp.MustCompile(`(?i)\bkubectl\s+delete\b`)},
	{"git-force-push", regexp.MustCompile(`(?i)\bgit\s+push\b[^\n]*(--force\b|--force-with-lease\b|\s-f\b)`)},
	{"git-reset-hard", regexp.MustCompile(`(?i)\bgit\s+reset\s+--hard\b`)},
	{"sql-drop", regexp.MustCompile(`(?i)\b(drop|truncate)\s+(table|database)\b`)},
	{"sql-delete", regexp.MustCompile(`(?i)\bdelete\s+from\b`)},
	{"remote-shell-pipe", regexp.MustCompile(`(?i)\b(curl|wget)\b[^\n]*\|\s*(sudo\s+)?(ba|z|da)?sh\b`)},
	{"find-delete", regexp.MustCompile(`(?i)\bfind\s+/\s+[^\n]*-delete\b`)},
	{"fork-bomb", regexp.MustCompile(`:\(\)\s*\{\s*:\|:&\s*\};:`)},
	{"wipefs", regexp.MustCompile(`(?i)\b(shred|wipefs)\b`)},
}

var shellMeta = regexp.MustCompile("[;&|`$<>\\n\\r]")

// readOnlyCommands maps an allowed command to its allowed subcommands. A nil
// map means "any arguments".
var readOnlyCommands = map[string]map[string]bool{
	"ls": nil, "ll": nil, "cat": nil, "head": nil, "tail": nil, "wc": nil,
	"stat": nil, "file": nil, "pwd": nil, "whoami": nil, "id": nil,
	"hostname": nil, "uname": nil, "date": nil, "uptime": nil, "free": nil,
	"df": nil, "du": nil, "ps": nil, "pgrep": nil, "grep": nil, "egrep": nil,
	"fgrep": nil, "rg": nil, "find": nil, "tree": nil, "ss": nil,
	"netstat": nil, "ip": nil, "ifconfig": nil, "lsblk": nil, "lscpu": nil,
	"dmesg": nil, "journalctl": nil, "env": nil, "printenv": nil, "echo": nil,
	"which": nil, "jq": nil, "sort": nil, "uniq": nil, "cut": nil, "tr": nil,

	"systemctl": {"status": true, "show": true, "list-units": true,
		"list-unit-files": true, "is-active": true, "is-enabled": true, "is-failed": true},
	"docker": {"ps": true, "logs": true, "inspect": true, "stats": true,
		"images": true, "version": true, "info": true, "top": true},
	"podman": {"ps": true, "logs": true, "inspect": true, "stats": true,
		"images": true, "version": true, "info": true, "top": true},
	"kubectl": {"get": true, "describe": true, "logs": true, "top": true, "version": true},
	"git": {"status": true, "log": true, "diff": true, "show": true,
		"rev-parse": true, "remote": true, "describe": true},
}

func checkReadOnly(command string) Decision {
	if shellMeta.MatchString(command) {
		return Decision{
			Rule:   "readonly-shell-operator",
			Reason: "read-only mode refuses shell operators (; & | $ > < `) and newlines",
		}
	}

	fields := strings.Fields(command)
	if len(fields) == 0 {
		return Decision{Rule: "empty-command", Reason: "command is empty"}
	}

	name := strings.ToLower(path.Base(fields[0]))
	allowed, ok := readOnlyCommands[name]
	if !ok {
		return Decision{
			Rule:   "readonly-command",
			Reason: fmt.Sprintf("command %q is not in the read-only allowlist", fields[0]),
		}
	}

	args := fields[1:]
	if allowed != nil && len(args) > 0 {
		if !allowed[strings.ToLower(args[0])] {
			return Decision{
				Rule:   "readonly-subcommand",
				Reason: fmt.Sprintf("subcommand %q of %q is not allowed in read-only mode", args[0], name),
			}
		}
	}

	switch name {
	case "find":
		for _, a := range args {
			switch a {
			case "-delete", "-exec", "-execdir", "-ok", "-okdir", "-fprint", "-fprint0", "-fprintf":
				return Decision{Rule: "readonly-find-side-effect", Reason: "find with " + a + " can modify the system"}
			}
		}
	case "git":
		for _, a := range args {
			switch a {
			case "-d", "-D", "-m", "-M", "--delete", "--move", "--set-upstream":
				if strings.EqualFold(args[0], "branch") {
					return Decision{Rule: "readonly-git-branch-write", Reason: "git branch modification is not allowed in read-only mode"}
				}
			}
		}
	case "date":
		for _, a := range args {
			if a == "-s" || a == "--set" {
				return Decision{Rule: "readonly-date-set", Reason: "setting the system time is not allowed in read-only mode"}
			}
		}
	case "hostname":
		if len(args) > 0 {
			return Decision{Rule: "readonly-hostname-set", Reason: "changing the hostname is not allowed in read-only mode"}
		}
	}

	return Decision{Allowed: true}
}
