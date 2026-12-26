// Package config loads and validates t-dev's user configuration.
//
// The config file is optional: built-in defaults apply when it is missing, and
// any field set in the file overrides the matching default.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"
)

// EnvPath names the environment variable that overrides the config file location.
const EnvPath = "T_DEV_CONFIG"

// Config is the root of the config file.
type Config struct {
	Project Project `yaml:"project"`
}

// Project configures the `t-dev project` tool.
type Project struct {
	// Root is the directory holding all projects. A leading ~ is expanded.
	Root string `yaml:"root"`
	// Dirs are created inside each new project, relative to the project dir.
	Dirs []string `yaml:"dirs"`
	// SecretsDir holds sensitive files (e.g. .env.production); it is created
	// with owner-only permissions.
	SecretsDir string `yaml:"secrets_dir"`
	// Files are created empty inside each new project, relative to the project dir.
	Files []string `yaml:"files"`
	// Windows are the tmux windows opened for a project.
	Windows []Window `yaml:"windows"`
}

// Window is one tmux window; Dir is relative to the project dir.
type Window struct {
	Name string `yaml:"name"`
	Dir  string `yaml:"dir"`
}

// Default returns the built-in configuration.
func Default() Config {
	return Config{Project: Project{
		Root:       "~/projects",
		Dirs:       []string{"repo/code", "utils"},
		SecretsDir: ".s",
		Files:      []string{"repo/code/__plan.md", "repo/code/__tasks.md", "repo/code/__notes.md"},
		Windows: []Window{
			{Name: "c", Dir: "repo/code"},
			{Name: "main", Dir: "repo/code"},
			{Name: "server", Dir: "repo/code"},
		},
	}}
}

// Path returns the config file location: $T_DEV_CONFIG if set, otherwise
// t-dev/config.yaml under the user config dir (usually ~/.config).
func Path() (string, error) {
	if p := os.Getenv(EnvPath); p != "" {
		return p, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("locate config dir: %w", err)
	}
	return filepath.Join(dir, "t-dev", "config.yaml"), nil
}

// Load reads the config at path over the defaults. A missing file is not an
// error. The result is validated and Root is expanded to an absolute path.
func Load(path string) (Config, error) {
	cfg := Default()
	data, err := os.ReadFile(filepath.Clean(path))
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return Config{}, fmt.Errorf("read config: %w", err)
	default:
		dec := yaml.NewDecoder(bytes.NewReader(data))
		dec.KnownFields(true)
		if err := dec.Decode(&cfg); err != nil && !errors.Is(err, io.EOF) {
			return Config{}, fmt.Errorf("parse config %s: %w", path, err)
		}
	}

	root, err := expandHome(cfg.Project.Root)
	if err != nil {
		return Config{}, err
	}
	cfg.Project.Root = root

	if err := cfg.Validate(); err != nil {
		return Config{}, fmt.Errorf("invalid config %s: %w", path, err)
	}
	return cfg, nil
}

// Validate reports every problem found in the config.
func (c Config) Validate() error {
	p := c.Project
	var errs []error
	if strings.TrimSpace(p.Root) == "" {
		errs = append(errs, errors.New("project.root must not be empty"))
	}
	for _, d := range p.Dirs {
		errs = append(errs, checkRel("project.dirs", d))
	}
	if p.SecretsDir != "" {
		errs = append(errs, checkRel("project.secrets_dir", p.SecretsDir))
	}
	for _, f := range p.Files {
		errs = append(errs, checkRel("project.files", f))
	}
	if len(p.Windows) == 0 {
		errs = append(errs, errors.New("project.windows must list at least one window"))
	}
	seen := map[string]bool{}
	for _, w := range p.Windows {
		switch {
		case strings.TrimSpace(w.Name) == "":
			errs = append(errs, errors.New("project.windows: name must not be empty"))
		case seen[w.Name]:
			errs = append(errs, fmt.Errorf("project.windows: duplicate name %q", w.Name))
		}
		seen[w.Name] = true
		if w.Dir != "" {
			errs = append(errs, checkRel("project.windows."+w.Name+".dir", w.Dir))
		}
	}
	return errors.Join(errs...)
}

// checkRel ensures p is a non-empty relative path that stays inside the project.
func checkRel(field, p string) error {
	switch {
	case strings.TrimSpace(p) == "":
		return fmt.Errorf("%s: empty path", field)
	case filepath.IsAbs(p):
		return fmt.Errorf("%s: %q must be relative to the project dir", field, p)
	case !filepath.IsLocal(p):
		return fmt.Errorf("%s: %q must stay inside the project dir", field, p)
	}
	return nil
}

func expandHome(p string) (string, error) {
	if p != "~" && !strings.HasPrefix(p, "~/") {
		return p, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("expand %q: %w", p, err)
	}
	return filepath.Join(home, strings.TrimPrefix(p, "~")), nil
}
