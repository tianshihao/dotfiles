package config

import "golang.org/x/sys/windows"

// Respect Documents redirection, including a separate drive or OneDrive.
func documents(_ string) (string, error) {
	return windows.KnownFolderPath(windows.FOLDERID_Documents, windows.KF_FLAG_DONT_VERIFY)
}
