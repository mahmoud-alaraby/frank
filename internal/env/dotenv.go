package env

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// ── DotEnv reader ─────────────────────────────────────────────────────────────

// DotEnv holds key-value pairs from a .env file, preserving insertion order.
type DotEnv struct {
	path   string
	pairs  []pair // ordered pairs (preserves original ordering)
	lookup map[string]int // key → index in pairs
}

type pair struct {
	key   string
	value string
	raw   string // original line (comments, blanks) when key == ""
}

// LoadDotEnv reads a .env file into a DotEnv struct.
// If the file does not exist, an empty DotEnv is returned without error.
func LoadDotEnv(path string) (*DotEnv, error) {
	d := &DotEnv{
		path:   path,
		lookup: make(map[string]int),
	}

	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return d, nil
	}
	if err != nil {
		return nil, fmt.Errorf("opening %s: %w", path, err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		k, v, ok := parseLine(line)
		if !ok {
			d.pairs = append(d.pairs, pair{raw: line})
			continue
		}
		idx := len(d.pairs)
		d.pairs = append(d.pairs, pair{key: k, value: v})
		d.lookup[k] = idx
	}
	return d, scanner.Err()
}

// Get returns the value for a key, and whether it was found.
func (d *DotEnv) Get(key string) (string, bool) {
	if idx, ok := d.lookup[key]; ok {
		return d.pairs[idx].value, true
	}
	return "", false
}

// Set upserts a key=value pair.
func (d *DotEnv) Set(key, value string) {
	if idx, ok := d.lookup[key]; ok {
		d.pairs[idx].value = value
		return
	}
	idx := len(d.pairs)
	d.pairs = append(d.pairs, pair{key: key, value: value})
	d.lookup[key] = idx
}

// Delete removes a key from the env.
func (d *DotEnv) Delete(key string) {
	if idx, ok := d.lookup[key]; ok {
		d.pairs[idx] = pair{raw: "# (removed) " + key}
		delete(d.lookup, key)
	}
}

// Save writes the DotEnv back to its original path.
func (d *DotEnv) Save() error {
	f, err := os.Create(d.path)
	if err != nil {
		return fmt.Errorf("saving %s: %w", d.path, err)
	}
	defer f.Close()

	w := bufio.NewWriter(f)
	for _, p := range d.pairs {
		if p.key == "" {
			fmt.Fprintln(w, p.raw)
		} else {
			fmt.Fprintf(w, "%s=%s\n", p.key, p.value)
		}
	}
	return w.Flush()
}

// Map returns all key-value pairs as a plain map (no ordering guaranteed).
func (d *DotEnv) Map() map[string]string {
	m := make(map[string]string, len(d.lookup))
	for k, idx := range d.lookup {
		m[k] = d.pairs[idx].value
	}
	return m
}

// Environ returns KEY=VALUE strings suitable for os/exec Env.
func (d *DotEnv) Environ() []string {
	out := make([]string, 0, len(d.lookup))
	for k, idx := range d.lookup {
		out = append(out, k+"="+d.pairs[idx].value)
	}
	return out
}

// parseLine parses a single .env line into key/value.
// Returns ok=false for comments and blank lines.
func parseLine(line string) (key, value string, ok bool) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return "", "", false
	}
	parts := strings.SplitN(line, "=", 2)
	if len(parts) != 2 {
		return "", "", false
	}
	k := strings.TrimSpace(parts[0])
	v := strings.TrimSpace(parts[1])
	// Strip surrounding quotes
	if len(v) >= 2 {
		if (v[0] == '"' && v[len(v)-1] == '"') ||
			(v[0] == '\'' && v[len(v)-1] == '\'') {
			v = v[1 : len(v)-1]
		}
	}
	return k, v, true
}
