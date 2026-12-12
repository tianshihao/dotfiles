package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// expand resolves paths only. Nothing from the manifest is passed to a shell.
func expand(target, home, platform string) (string, error) {
	var failure error
	dst := os.Expand(target, func(key string) string {
		if failure != nil {
			return ""
		}
		var value string
		switch key {
		case "HOME":
			value = home
		case "DOCUMENTS":
			value, failure = documents(home)
		case "APPDATA", "LOCALAPPDATA":
			value = appData(home, key)
		case "XDG_CONFIG_HOME", "MAC_CONFIG_HOME":
			value = os.Getenv("XDG_CONFIG_HOME")
			if value == "" {
				value = filepath.Join(home, ".config")
				if key == "MAC_CONFIG_HOME" {
					value = filepath.Join(home, "Library", "Application Support")
				}
			}
		case "NVIM_CONFIG":
			appName := os.Getenv("NVIM_APPNAME")
			if appName == "" {
				appName = "nvim"
			}
			if !filepath.IsLocal(appName) || appName == "." || hasParent(appName) {
				failure = fmt.Errorf("invalid NVIM_APPNAME %q", appName)
				return ""
			}
			root := os.Getenv("XDG_CONFIG_HOME")
			if root == "" {
				root = filepath.Join(home, ".config")
				if platform == "windows" {
					root = appData(home, "LOCALAPPDATA")
				}
			}
			value = filepath.Join(root, appName)
		default:
			value = os.Getenv(key)
		}
		if value == "" && failure == nil {
			failure = fmt.Errorf("unresolved variable %q", key)
		}
		return value
	})
	if failure != nil {
		return "", failure
	}
	if dst == "~" || strings.HasPrefix(dst, "~/") {
		dst = home + dst[1:]
	}
	dst = filepath.FromSlash(dst)
	if !filepath.IsAbs(dst) || hasParent(dst) || strings.ContainsAny(dst, "\r\n\x00\x1b") {
		return "", fmt.Errorf("invalid target %q (use an absolute path or ~/)", target)
	}
	return filepath.Clean(dst), nil
}

func hasParent(s string) bool {
	for _, segment := range strings.Split(filepath.ToSlash(s), "/") {
		if segment == ".." {
			return true
		}
	}
	return false
}

// In a Codex sandbox LOCALAPPDATA can point at a temporary AppContainer.
// Keep custom locations, but never use that ephemeral directory as a target.
func appData(home, key string) string {
	value := os.Getenv(key)
	if value != "" && !strings.HasPrefix(strings.ToLower(filepath.Base(value)), "#!sandbox") {
		return value
	}
	folder := "Local"
	if key == "APPDATA" {
		folder = "Roaming"
	}
	return filepath.Join(home, "AppData", folder)
}
