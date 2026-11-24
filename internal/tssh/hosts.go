package tssh

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const maxIncludeDepth = 8

// Host is an ssh_config Host entry. Matching and option inheritance are
// intentionally simplified: we only need a list of usable destinations.
type Host struct {
	Name       string `json:"name"`
	HostName   string `json:"hostname,omitempty"`
	User       string `json:"user,omitempty"`
	Port       int    `json:"port,omitempty"`
	ConfigFile string `json:"config_file,omitempty"`
	Allowed    bool   `json:"allowed"`
}

type HostsResult struct {
	Hosts       []Host   `json:"hosts"`
	Total       int      `json:"total"`
	FilteredOut int      `json:"filtered_out"`
	Whitelist   []string `json:"whitelist,omitempty"`
	ConfigFile  string   `json:"config_file"`
	Warnings    []string `json:"warnings,omitempty"`
}

type configParser struct {
	hosts    []*Host
	index    map[string]*Host
	visited  map[string]bool
	warnings []string
}

func parseSSHConfig(file string) ([]Host, []string, error) {
	p := &configParser{
		index:   make(map[string]*Host),
		visited: make(map[string]bool),
	}
	// SSH treats a missing Include target as an empty match, but a missing
	// top-level config is worth reporting to the caller.
	if err := p.parseFile(file, 0); err != nil {
		return nil, p.warnings, err
	}
	out := make([]Host, 0, len(p.hosts))
	for _, h := range p.hosts {
		out = append(out, *h)
	}
	return out, p.warnings, nil
}

func (p *configParser) parseFile(file string, depth int) error {
	abs, err := filepath.Abs(file)
	if err != nil {
		abs = file
	}
	if p.visited[abs] {
		return nil
	}
	p.visited[abs] = true

	if depth > maxIncludeDepth {
		p.warnf("include depth limit reached at %s", file)
		return nil
	}

	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()

	var current []*Host
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, rest := splitDirective(line)
		switch strings.ToLower(key) {
		case "host":
			current = p.addHosts(rest, file)
		case "match":
			current = nil
		case "include":
			for _, inc := range strings.Fields(rest) {
				p.include(inc, filepath.Dir(abs), depth)
			}
		case "hostname", "user", "port":
			if len(current) > 0 {
				applyOption(current, strings.ToLower(key), rest)
			}
		}
	}
	if err := sc.Err(); err != nil {
		p.warnf("reading %s: %v", file, err)
	}
	return nil
}

func (p *configParser) include(pattern, dir string, depth int) {
	pat := expandUser(pattern)
	if !filepath.IsAbs(pat) {
		pat = filepath.Join(dir, pat)
	}
	matches, err := filepath.Glob(pat)
	if err != nil {
		p.warnf("bad Include pattern %q: %v", pattern, err)
		return
	}
	for _, m := range matches {
		if err := p.parseFile(m, depth+1); err != nil {
			p.warnf("Include %s: %v", m, err)
		}
	}
}

func (p *configParser) addHosts(rest, file string) []*Host {
	var out []*Host
	for _, name := range strings.Fields(rest) {
		name = strings.Trim(name, `"'`)
		// Wildcard and negation patterns are not connectable destinations.
		if name == "" || strings.ContainsAny(name, "*?!") {
			continue
		}
		h := p.index[name]
		if h == nil {
			h = &Host{Name: name, ConfigFile: file}
			p.index[name] = h
			p.hosts = append(p.hosts, h)
		}
		out = append(out, h)
	}
	return out
}

func (p *configParser) warnf(format string, args ...any) {
	p.warnings = append(p.warnings, fmt.Sprintf(format, args...))
}

func applyOption(hosts []*Host, key, value string) {
	value = strings.TrimSpace(strings.Trim(value, `"'`))
	if value == "" {
		return
	}
	for _, h := range hosts {
		switch key {
		case "hostname":
			if h.HostName == "" {
				h.HostName = value
			}
		case "user":
			if h.User == "" {
				h.User = value
			}
		case "port":
			if h.Port == 0 {
				if n, err := strconv.Atoi(value); err == nil && n > 0 && n < 65536 {
					h.Port = n
				}
			}
		}
	}
}

// splitDirective splits "Key value", "Key=value" and "Key = value".
func splitDirective(line string) (key, rest string) {
	if i := strings.IndexAny(line, " \t="); i >= 0 {
		rest = strings.TrimLeft(line[i:], "= \t")
		return line[:i], strings.TrimSpace(rest)
	}
	return line, ""
}

func expandUser(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, strings.TrimLeft(p[1:], `/\`))
		}
	}
	return p
}
