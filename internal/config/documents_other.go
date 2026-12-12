//go:build !windows

package config

import "path/filepath"

func documents(home string) (string, error) {
	return filepath.Join(home, "Documents"), nil
}
