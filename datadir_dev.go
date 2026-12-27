//go:build !production

package main

import (
	"errors"
	"path/filepath"
	"runtime"
)

// dataDir is where a development build keeps its database: .data/ at the
// repository root (gitignored), so `make dev` never opens, migrates or
// edits the installed release's data.
//
// The root comes from this file's compile-time path rather than the
// working directory, which is / when the .dev.app is opened from Finder.
// That path is absolute only because dev builds skip -trimpath; release
// builds carry the `production` tag and use datadir_production.go.
func dataDir() (string, error) {
	_, file, _, ok := runtime.Caller(0)
	if !ok || !filepath.IsAbs(file) {
		return "", errors.New("locate the repository for the development data dir")
	}
	return filepath.Join(filepath.Dir(file), ".data"), nil
}
