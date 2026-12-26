package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(p, []byte(body), 0o600))
	return p
}

func TestDefaultIsValid(t *testing.T) {
	require.NoError(t, Default().Validate())
}

func TestLoadMissingFileUsesDefaults(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	cfg, err := Load(filepath.Join(t.TempDir(), "nope.yaml"))
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(home, "projects"), cfg.Project.Root)
	assert.Equal(t, Default().Project.Windows, cfg.Project.Windows)
}

func TestLoadEmptyFileUsesDefaults(t *testing.T) {
	cfg, err := Load(writeConfig(t, ""))
	require.NoError(t, err)
	assert.Equal(t, Default().Project.Dirs, cfg.Project.Dirs)
}

func TestLoadOverridesDefaults(t *testing.T) {
	cfg, err := Load(writeConfig(t, `
project:
  root: /srv/work
  windows:
    - name: editor
      dir: repo/code
`))
	require.NoError(t, err)
	assert.Equal(t, "/srv/work", cfg.Project.Root)
	assert.Equal(t, []Window{{Name: "editor", Dir: "repo/code"}}, cfg.Project.Windows)
	assert.Equal(t, Default().Project.Files, cfg.Project.Files, "unset fields keep defaults")
}

func TestLoadRejectsUnknownFields(t *testing.T) {
	_, err := Load(writeConfig(t, "project:\n  rooot: /x\n"))
	assert.ErrorContains(t, err, "rooot")
}

func TestValidate(t *testing.T) {
	tests := map[string]struct {
		mutate func(*Project)
		want   string
	}{
		"empty root":     {func(p *Project) { p.Root = "" }, "root must not be empty"},
		"absolute dir":   {func(p *Project) { p.Dirs = []string{"/etc"} }, "must be relative"},
		"escaping file":  {func(p *Project) { p.Files = []string{"../x.md"} }, "must stay inside"},
		"escaping .s":    {func(p *Project) { p.SecretsDir = "../s" }, "must stay inside"},
		"no windows":     {func(p *Project) { p.Windows = nil }, "at least one window"},
		"duplicate name": {func(p *Project) { p.Windows = append(p.Windows, Window{Name: "c"}) }, "duplicate name"},
		"blank name":     {func(p *Project) { p.Windows = []Window{{Name: " "}} }, "name must not be empty"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			cfg := Default()
			tc.mutate(&cfg.Project)
			assert.ErrorContains(t, cfg.Validate(), tc.want)
		})
	}
}

func TestPathEnvOverride(t *testing.T) {
	t.Setenv(EnvPath, "/tmp/custom.yaml")
	p, err := Path()
	require.NoError(t, err)
	assert.Equal(t, "/tmp/custom.yaml", p)
}

func TestPathDefault(t *testing.T) {
	t.Setenv(EnvPath, "")
	t.Setenv("XDG_CONFIG_HOME", "/cfg")
	p, err := Path()
	require.NoError(t, err)
	assert.Equal(t, "/cfg/t-dev/config.yaml", p)
}
