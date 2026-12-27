package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

// newDBPath returns a path for a database that does not exist yet.
func newDBPath(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "with space")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	return filepath.Join(dir, "migrate.db")
}

func schemaVersion(t *testing.T, path string) int {
	t.Helper()
	db, err := sql.Open("sqlite", dsn(path))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	var version int
	if err := db.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		t.Fatalf("read user_version: %v", err)
	}
	return version
}

func tableExists(t *testing.T, path, name string) bool {
	t.Helper()
	db, err := sql.Open("sqlite", dsn(path))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, name).Scan(&n); err != nil {
		t.Fatalf("query sqlite_master: %v", err)
	}
	return n > 0
}

// Two copies of the app launched at once (a release and a dev build, or a
// double click) must not both run the same step: the loser used to fail
// with "table tags already exists" and leave the schema half-upgraded.
func TestConcurrentOpenMigratesOnce(t *testing.T) {
	path := newDBPath(t)
	old, err := sql.Open("sqlite", dsn(path))
	if err != nil {
		t.Fatalf("open old database: %v", err)
	}
	for i := range versionBeforeTags {
		if _, err := old.Exec(migrations[i]); err != nil {
			t.Fatalf("old migration step %d: %v", i, err)
		}
	}
	if _, err := old.Exec(fmt.Sprintf(`PRAGMA user_version = %d`, versionBeforeTags)); err != nil {
		t.Fatalf("set old user_version: %v", err)
	}
	old.Close()

	const copies = 6
	var wg sync.WaitGroup
	errs := make(chan error, copies)
	for range copies {
		wg.Go(func() {
			s, err := Open(path)
			if err != nil {
				errs <- err
				return
			}
			s.Close()
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Errorf("Open: %v", err)
	}
	if got := schemaVersion(t, path); got != len(migrations) {
		t.Errorf("user_version = %d, want %d", got, len(migrations))
	}
}

// A step that fails halfway must leave nothing behind, so the next launch
// retries it from scratch instead of tripping over its first half.
func TestFailedStepRollsBack(t *testing.T) {
	path := newDBPath(t)

	saved := migrations
	t.Cleanup(func() { migrations = saved })
	migrations = append(append([]string(nil), saved...),
		`CREATE TABLE half_done (id INTEGER);
		 INSERT INTO no_such_table VALUES (1);`)

	if s, err := Open(path); err == nil {
		s.Close()
		t.Fatal("Open succeeded, want the failing step's error")
	}
	if tableExists(t, path, "half_done") {
		t.Error("half_done exists: the failed step was not rolled back")
	}
	// Every step before the failing one stays applied.
	if got := schemaVersion(t, path); got != len(saved) {
		t.Errorf("user_version = %d, want %d", got, len(saved))
	}

	migrations = saved
	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open after the bad step is gone: %v", err)
	}
	s.Close()
}

// A database written by a newer release keeps its version: lowering it
// would make that release replay steps it has already applied.
func TestNewerSchemaVersionIsKept(t *testing.T) {
	path := newDBPath(t)
	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if _, err := s.db.Exec(fmt.Sprintf(`PRAGMA user_version = %d`, len(migrations)+1)); err != nil {
		t.Fatalf("bump user_version: %v", err)
	}
	s.Close()

	s, err = Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	s.Close()
	if got := schemaVersion(t, path); got != len(migrations)+1 {
		t.Errorf("user_version = %d, want %d", got, len(migrations)+1)
	}
}
