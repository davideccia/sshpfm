//go:build production

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// dataDir is where a release keeps its database: the user's config dir,
// shared by every installed version of the app.
func dataDir() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve user config dir: %w", err)
	}
	return filepath.Join(configDir, "sshpfm"), nil
}
