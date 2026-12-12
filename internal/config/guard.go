package config

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"
)

// Validate a concrete destination, including previously managed deletions.
// Application directories can share parents, but not individual files.
func (c *Config) ValidateTarget(name, target, repo, state string) error {
	target = strings.ToLower(filepath.Clean(target))
	for _, dir := range []string{repo, state} {
		rel, err := filepath.Rel(strings.ToLower(filepath.Clean(dir)), target)
		if err == nil && filepath.IsLocal(rel) {
			return fmt.Errorf("%s: destination inside repository or state directory: %s", name, target)
		}
	}
	for other, a := range c.Apps {
		if name == other {
			continue
		}
		rel, err := filepath.Rel(strings.ToLower(a.Target), target)
		if err != nil || !filepath.IsLocal(rel) {
			continue
		}
		patterns := a.Include
		if a.Rename != "" {
			patterns = []string{a.Rename}
		}
		for _, pattern := range patterns {
			if ok, _ := path.Match(strings.ToLower(pattern), filepath.ToSlash(rel)); ok {
				return fmt.Errorf("%s and %s both manage %s", name, other, target)
			}
		}
	}
	return nil
}
