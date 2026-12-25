// Package config defines the local archive and validation policy for one drill.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

type Config struct {
	Backup     Backup     `yaml:"backup"`
	Timeouts   Timeouts   `yaml:"timeouts"`
	Objectives Objectives `yaml:"objectives"`
	Schemas    []string   `yaml:"schemas,omitempty"`
	Tables     []Table    `yaml:"tables,omitempty"`
	Relations  []Relation `yaml:"relations,omitempty"`
	Checks     []Check    `yaml:"checks,omitempty"`
}

type Backup struct {
	Path       string    `yaml:"path"`
	CapturedAt time.Time `yaml:"captured_at,omitempty"`
}

type Timeouts struct {
	Ready      time.Duration `yaml:"ready"`
	Restore    time.Duration `yaml:"restore"`
	Validation time.Duration `yaml:"validation"`
}

type Objectives struct {
	RTO time.Duration `yaml:"rto"`
	RPO time.Duration `yaml:"rpo"`
}

type Table struct {
	Name    string `yaml:"name"`
	MinRows int64  `yaml:"min_rows"`
}

type Relation struct {
	Child  string `yaml:"child"`
	Parent string `yaml:"parent"`
}

type Check struct {
	Name string `yaml:"name"`
	SQL  string `yaml:"sql"`
}

func Defaults() Config {
	return Config{
		Timeouts:   Timeouts{Ready: time.Minute, Restore: 10 * time.Minute, Validation: 5 * time.Minute},
		Objectives: Objectives{RTO: 5 * time.Minute, RPO: 24 * time.Hour},
	}
}

const maxBytes = 1 << 20

var yamlLine = regexp.MustCompile(`\bline ([0-9]+):`)

// Decoder diagnostics can contain the user's query or other scalar values.
// Retain the line number and a fixed hint, never the original value.
func yamlError(err error, hint string) error {
	if m := yamlLine.FindStringSubmatch(err.Error()); m != nil {
		return fmt.Errorf("line %s: %s", m[1], hint)
	}
	return errors.New(hint)
}

// Load resolves relative archive paths against the YAML file's directory.
func Load(path string) (Config, error) {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return Config{}, errors.New("expected a readable YAML configuration file")
	}
	f, err := os.Open(path)
	if err != nil {
		return Config{}, errors.New("cannot open configuration file")
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return Config{}, errors.New("cannot read configuration file")
	}
	if len(data) > maxBytes {
		return Config{}, errors.New("configuration exceeds 1 MiB")
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	var doc yaml.Node
	if err := dec.Decode(&doc); err != nil {
		return Config{}, yamlError(err, "expected a valid YAML document")
	}
	var extra yaml.Node
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return Config{}, errors.New("expected exactly one YAML document")
	}
	if err := checkNode(&doc); err != nil {
		return Config{}, err
	}
	// Node.Decode does not support KnownFields, so decode the bounded input
	// again to reject spelling mistakes in nested structs as well.
	dec = yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	c := Defaults()
	if err := dec.Decode(&c); err != nil {
		return Config{}, yamlError(err, "check for unknown or duplicate keys and invalid value types")
	}
	if err := c.Validate(); err != nil {
		return Config{}, err
	}
	if !filepath.IsAbs(c.Backup.Path) {
		c.Backup.Path, err = filepath.Abs(filepath.Join(filepath.Dir(path), c.Backup.Path))
		if err != nil {
			return Config{}, errors.New("cannot resolve backup.path relative to the policy")
		}
	}
	return c, nil
}

// YAML nulls can silently discard list items or leave defaults unchanged.
// Check scalar types before the decoder can coerce them into Go values.
func checkNode(n *yaml.Node) error {
	if n.Kind == yaml.AliasNode || n.ShortTag() == "!!null" || n.ShortTag() == "!!merge" {
		return fmt.Errorf("line %d: nulls, aliases and merges are unsupported", n.Line)
	}
	for i, child := range n.Content {
		if n.Kind == yaml.MappingNode && i%2 == 0 {
			v := n.Content[i+1]
			switch child.Value {
			case "min_rows":
				if v.ShortTag() != "!!int" {
					return fmt.Errorf("line %d: min_rows must be an integer", v.Line)
				}
			case "captured_at":
				if t, err := time.Parse(time.RFC3339, v.Value); err != nil || t.IsZero() {
					return fmt.Errorf("line %d: captured_at must be a nonzero RFC3339 timestamp", v.Line)
				}
			}
		}
		if err := checkNode(child); err != nil {
			return err
		}
	}
	return nil
}

// Write creates a new file without replacing an existing configuration.
func Write(path string, c Config) error {
	if err := c.Validate(); err != nil {
		return err
	}
	data, err := yaml.Marshal(c)
	if err != nil {
		return err
	}
	if len(data) > maxBytes {
		return errors.New("configuration exceeds 1 MiB")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	return errors.Join(err, f.Close())
}

var (
	identifier = regexp.MustCompile(`^[a-z_][a-z0-9_]{0,62}$`)
	checkName  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_. -]{0,95}$`)
	selectSQL  = regexp.MustCompile(`(?i)^select[ \t\r\n]`)
)

func qualified(name string, parts int) bool {
	names := strings.Split(name, ".")
	if len(names) != parts {
		return false
	}
	for _, s := range names {
		if !identifier.MatchString(s) {
			return false
		}
	}
	return true
}

func (c Config) Validate() error {
	if strings.TrimSpace(c.Backup.Path) == "" || strings.ContainsAny(c.Backup.Path, "\r\n\x00") {
		return errors.New("backup.path must be a local file path")
	}
	if c.Timeouts.Ready <= 0 || c.Timeouts.Restore <= 0 || c.Timeouts.Validation <= 0 {
		return errors.New("timeouts must be positive durations")
	}
	if c.Objectives.RTO <= 0 || c.Objectives.RPO <= 0 {
		return errors.New("objectives.rto and objectives.rpo must be positive durations")
	}
	schemas := make(map[string]bool)
	for i, s := range c.Schemas {
		if !identifier.MatchString(s) || schemas[s] {
			return fmt.Errorf("schemas[%d]: expected a unique lowercase identifier", i)
		}
		schemas[s] = true
	}
	tables := make(map[string]bool)
	for i, t := range c.Tables {
		if !qualified(t.Name, 2) || tables[t.Name] || t.MinRows < 0 {
			return fmt.Errorf("tables[%d]: expected unique schema.table and nonnegative min_rows", i)
		}
		tables[t.Name] = true
	}
	relations := make(map[Relation]bool)
	for i, r := range c.Relations {
		if !qualified(r.Child, 3) || !qualified(r.Parent, 3) || relations[r] {
			return fmt.Errorf("relations[%d]: expected a unique pair of schema.table.column names", i)
		}
		relations[r] = true
	}
	// Reserve built-in result labels so automation can key by check name.
	checks := map[string]bool{"database": true}
	for i, ch := range c.Checks {
		if !checkName.MatchString(ch.Name) || strings.TrimSpace(ch.Name) != ch.Name || checks[ch.Name] ||
			strings.HasPrefix(ch.Name, "schema ") || strings.HasPrefix(ch.Name, "table ") ||
			strings.HasPrefix(ch.Name, "relation ") {
			return fmt.Errorf("checks[%d]: invalid, reserved or duplicate check name", i)
		}
		checks[ch.Name] = true
		// Limit the accepted query shape. PostgreSQL must enforce privileges
		// and read-only execution even for SELECT statements.
		q := strings.TrimSpace(ch.SQL)
		if !selectSQL.MatchString(q) || strings.ContainsAny(q, ";\\\x00") ||
			strings.Contains(q, "--") || strings.Contains(q, "/*") || strings.Contains(q, "*/") {
			return fmt.Errorf("checks[%d].sql: use one SELECT without comments, semicolons or backslashes", i)
		}
	}
	return nil
}
