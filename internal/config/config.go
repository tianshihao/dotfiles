// Package config loads dotfiles.yaml and resolves application paths for this host.
package config

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

type Config struct {
	Apps map[string]App
}

// Source and Target are absolute directories, even for a single-file rule.
// Include uses '/' on every platform. Rename is only set for a renamed file.
type App struct {
	Single  bool
	Source  string
	Target  string
	Include []string
	Rename  string
	Check   string
}

type rule struct {
	Source    string
	Target    string
	Include   []string
	Check     string
	Platforms []string
	Windows   override
	Darwin    override
	Linux     override
}

type override struct{ Target string }

var appName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

func Load(filename string) (*Config, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	abs, err := filepath.Abs(filename)
	if err != nil {
		return nil, err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	cfg, err := decode(f, filepath.Dir(abs), home, runtime.GOOS)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filename, err)
	}
	return cfg, nil
}

func decode(r io.Reader, root, home, platform string) (*Config, error) {
	var file struct{ Apps map[string]rule }
	dec := yaml.NewDecoder(r)
	dec.KnownFields(true)
	if err := dec.Decode(&file); err != nil {
		return nil, fmt.Errorf("invalid YAML: %w", err)
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return nil, errors.New("expected exactly one YAML document")
	}
	cfg := &Config{Apps: make(map[string]App)}
	for name, rule := range file.Apps {
		if !appName.MatchString(name) {
			return nil, fmt.Errorf("invalid app name %q (use lowercase letters, digits and hyphens)", name)
		}
		if err := rule.validate(); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if len(rule.Platforms) > 0 && !slices.Contains(rule.Platforms, platform) {
			continue
		}
		app, err := rule.resolve(name, root, home, platform)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		cfg.Apps[name] = app
	}
	if len(cfg.Apps) == 0 {
		return nil, fmt.Errorf("no apps enabled on %s", platform)
	}
	return cfg, nil
}

func (r rule) validate() error {
	if !fs.ValidPath(r.Source) || !filepath.IsLocal(r.Source) || strings.ContainsAny(r.Source, `\:*?[]`) {
		return errors.New("source must be a relative path inside the repository using /")
	}
	if r.Target == "" {
		return errors.New("target is required")
	}
	if r.Check != "" && r.Check != "nvim" {
		return fmt.Errorf("unsupported check %q", r.Check)
	}
	if r.Platforms != nil && len(r.Platforms) == 0 {
		return errors.New("platforms is empty")
	}
	for _, p := range r.Platforms {
		if p != "windows" && p != "linux" && p != "darwin" {
			return fmt.Errorf("unknown platform %q", p)
		}
	}
	if r.Include != nil && len(r.Include) == 0 {
		return errors.New("include is empty")
	}
	for _, pattern := range r.Include {
		_, err := path.Match(pattern, "")
		if err != nil || !fs.ValidPath(pattern) || pattern == "." || strings.ContainsAny(pattern, `\:`) || strings.Contains(pattern, "**") {
			return fmt.Errorf("invalid include %q (use relative paths and single-segment wildcards)", pattern)
		}
	}
	return nil
}

func (r rule) resolve(name, root, home, platform string) (App, error) {
	target := r.Target
	if p := (map[string]override{"windows": r.Windows, "darwin": r.Darwin, "linux": r.Linux})[platform]; p.Target != "" {
		target = p.Target
	}
	// Use a machine-local override without committing a host-specific path.
	envName := "DOTCTL_TARGET_" + strings.ToUpper(strings.ReplaceAll(name, "-", "_"))
	if value, ok := os.LookupEnv(envName); ok {
		target = value
	}
	dst, err := expand(target, home, platform)
	if err != nil {
		return App{}, err
	}
	app := App{Source: filepath.Join(root, filepath.FromSlash(r.Source)), Target: dst, Include: r.Include, Check: r.Check}
	if r.Include == nil {
		app.Single = true
		if r.Source == "." || filepath.Dir(dst) == dst || strings.HasSuffix(target, "/") || r.Check == "nvim" {
			return App{}, errors.New("directory rules require an include list")
		}
		srcFile, dstFile := filepath.Base(app.Source), filepath.Base(dst)
		app.Source, app.Target = filepath.Dir(app.Source), filepath.Dir(dst)
		app.Include = []string{srcFile}
		if dstFile != srcFile {
			app.Rename = dstFile
		}
	}
	return app, nil
}
