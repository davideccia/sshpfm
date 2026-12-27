package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"

	"sshpfm/internal/vault"

	_ "modernc.org/sqlite"
)

// ErrNotFound is returned when an operation targets a connection id that
// does not exist.
var ErrNotFound = errors.New("connection not found")

// ErrNoVault is returned by Vault when the master key has never been set.
var ErrNoVault = errors.New("no vault configured")

// ErrLocked is returned when an operation needs the master key and Unlock
// has not been called.
var ErrLocked = errors.New("vault is locked")

// Connection represents a local SSH port-forwarding profile:
// ssh -L LocalPort:localhost:RemoteBindPort Username@Host:SSHPort
type Connection struct {
	ID             int64  `json:"id"`
	Label          string `json:"label"`
	Host           string `json:"host"`
	SSHPort        int    `json:"sshPort"`
	Username       string `json:"username"`
	RemoteBindPort int    `json:"remoteBindPort"`
	LocalPort      int    `json:"localPort"`

	// Password is write-only across the Wails bridge: Redacted drops it
	// before a profile reaches the frontend. On Update, nil means "leave
	// the stored password alone" and a pointer to "" means "remove it".
	Password *string `json:"password"`

	// HasPassword is read-only. It tells the UI that a password exists
	// without ever sending the secret itself.
	HasPassword bool `json:"hasPassword"`

	// Tags is read-only: the Tags attached to this Connection, ordered by
	// label. Never nil on a profile read from the store.
	Tags []Tag `json:"tags"`

	// TagIDs and NewTags are write-only and together describe the full set
	// of Tags the Connection should carry after Create or Update: existing
	// Tags by id, plus Tags the form typed in that may not exist yet. The
	// set is always replaced, never merged, so leaving both empty removes
	// every Tag.
	TagIDs  []int64 `json:"tagIds,omitempty"`
	NewTags []Tag   `json:"newTags,omitempty"`
}

// Redacted returns a copy safe to hand to the frontend: the secret is
// dropped and only its presence survives.
func (c Connection) Redacted() Connection {
	c.Password = nil
	return c
}

// validate applies defaults and reports whether the profile is usable.
func (c *Connection) validate() error {
	if c.Label == "" {
		return fmt.Errorf("label is required")
	}
	if c.Host == "" {
		return fmt.Errorf("host is required")
	}
	if c.Username == "" {
		return fmt.Errorf("username is required")
	}
	if c.SSHPort == 0 {
		c.SSHPort = 22
	}
	if !validPort(c.SSHPort) {
		return fmt.Errorf("invalid ssh port: %d", c.SSHPort)
	}
	if !validPort(c.RemoteBindPort) {
		return fmt.Errorf("invalid remote bind port: %d", c.RemoteBindPort)
	}
	if !validPort(c.LocalPort) {
		return fmt.Errorf("invalid local port: %d", c.LocalPort)
	}
	return nil
}

func validPort(p int) bool {
	return p >= 1 && p <= 65535
}

// Store persists Connection profiles in a local SQLite database.
//
// It holds the derived master key rather than leaving encryption to its
// callers: sealing inside the store is what guarantees no code path can
// write an SSH password to disk in the clear.
type Store struct {
	db  *sql.DB
	key *vault.Key
}

// migrations are applied in order, and PRAGMA user_version records how
// many have run. Databases written before the pragma existed report 0,
// so the first step is the original schema and stays idempotent.
//
// Never edit an entry that has shipped; append a new one instead.
var migrations = []string{
	`CREATE TABLE IF NOT EXISTS connections (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		label TEXT NOT NULL,
		host TEXT NOT NULL,
		ssh_port INTEGER NOT NULL,
		username TEXT NOT NULL,
		remote_bind_port INTEGER NOT NULL,
		local_port INTEGER NOT NULL
	);`,

	`ALTER TABLE connections ADD COLUMN password_enc BLOB;`,

	// CHECK (id = 1) is the SQLite idiom for a table that may only ever
	// hold one row.
	`CREATE TABLE IF NOT EXISTS vault (
		id            INTEGER PRIMARY KEY CHECK (id = 1),
		salt          BLOB NOT NULL,
		verifier      BLOB NOT NULL,
		argon_time    INTEGER NOT NULL,
		argon_memory  INTEGER NOT NULL,
		argon_threads INTEGER NOT NULL
	);`,

	// Tag labels are unique case-insensitively: "Prod" and "prod" are the
	// same Tag. Deleting either side of a link drops the link, never the
	// other side.
	`CREATE TABLE tags (
		id    INTEGER PRIMARY KEY AUTOINCREMENT,
		label TEXT NOT NULL UNIQUE COLLATE NOCASE,
		color TEXT NOT NULL
	);
	CREATE TABLE connection_tags (
		connection_id INTEGER NOT NULL REFERENCES connections(id) ON DELETE CASCADE,
		tag_id        INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
		PRIMARY KEY (connection_id, tag_id)
	);
	CREATE INDEX connection_tags_tag ON connection_tags(tag_id);`,
}

// Open creates (if needed) and opens the SQLite database at path,
// bringing its schema up to date.
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", dsn(path))
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	// A desktop app has a single writer; one connection avoids SQLITE_BUSY
	// entirely and keeps the WAL/pragma state consistent across queries.
	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("open sqlite %s: %w", path, err)
	}

	if err := migrate(db); err != nil {
		db.Close()
		return nil, err
	}

	return &Store{db: db}, nil
}

// migrate runs every migration the database has not seen yet.
// migrate applies the pending migrations one transaction per step, each
// bumping user_version in the same transaction, so a crash or a failing
// step leaves the schema at the last complete step rather than halfway
// through one.
func migrate(db *sql.DB) error {
	ctx := context.Background()
	// BEGIN IMMEDIATE has to run on the connection that later commits, so
	// the steps share one pinned connection rather than the pool.
	conn, err := db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("migrate schema: %w", err)
	}
	defer conn.Close()

	for {
		done, err := migrateStep(ctx, conn)
		if err != nil {
			return err
		}
		if done {
			return nil
		}
	}
}

// migrateStep applies the next pending migration, if any, and reports
// whether the schema was already current.
//
// BEGIN IMMEDIATE takes the write lock before user_version is read. A
// second copy of the app opening the same file at the same moment waits
// on it (busy_timeout), then reads the version the first one committed and
// skips the step, instead of replaying it and failing on a table that now
// exists.
func migrateStep(ctx context.Context, conn *sql.Conn) (done bool, err error) {
	if _, err := conn.ExecContext(ctx, `BEGIN IMMEDIATE`); err != nil {
		return false, fmt.Errorf("migrate schema: begin: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			// The step's error is the one worth reporting.
			_, _ = conn.ExecContext(ctx, `ROLLBACK`)
		}
	}()

	var version int
	if err := conn.QueryRowContext(ctx, `PRAGMA user_version`).Scan(&version); err != nil {
		return false, fmt.Errorf("read schema version: %w", err)
	}

	// A version past the end comes from a newer release: left as it is,
	// since lowering it would make that release replay its own steps.
	done = version >= len(migrations)
	if !done {
		if _, err := conn.ExecContext(ctx, migrations[version]); err != nil {
			return false, fmt.Errorf("migrate schema step %d: %w", version, err)
		}
		// PRAGMA does not accept bind parameters, so the value is
		// formatted in. It is a step index, never user input.
		if _, err := conn.ExecContext(ctx, fmt.Sprintf(`PRAGMA user_version = %d`, version+1)); err != nil {
			return false, fmt.Errorf("set schema version: %w", err)
		}
	}

	if _, err := conn.ExecContext(ctx, `COMMIT`); err != nil {
		return false, fmt.Errorf("migrate schema: commit: %w", err)
	}
	committed = true
	return done, nil
}

// Unlock installs the derived master key, enabling the password column.
// Until it is called, reading a profile that has a password fails with
// ErrLocked rather than silently returning a profile without one.
func (s *Store) Unlock(k vault.Key) {
	s.key = &k
}

// Lock drops the master key. It is called at shutdown so the key does not
// outlive the window.
func (s *Store) Lock() {
	s.key = nil
}

// IsUnlocked reports whether the master key is loaded.
func (s *Store) IsUnlocked() bool {
	return s.key != nil
}

// dsn builds a modernc.org/sqlite connection string with the pragmas the
// app relies on. The path is escaped so spaces in it survive the URI form.
func dsn(path string) string {
	return "file:" + url.PathEscape(path) +
		"?_pragma=busy_timeout(5000)" +
		"&_pragma=journal_mode(WAL)" +
		"&_pragma=foreign_keys(1)"
}

// Close releases the underlying database handle.
func (s *Store) Close() error {
	return s.db.Close()
}

const selectColumns = `SELECT id, label, host, ssh_port, username, remote_bind_port, local_port, password_enc FROM connections`

// scanConnection reads one row and decrypts its password, if any.
func (s *Store) scanConnection(row interface{ Scan(...any) error }) (Connection, error) {
	c := Connection{Tags: []Tag{}}
	var enc []byte
	if err := row.Scan(&c.ID, &c.Label, &c.Host, &c.SSHPort, &c.Username, &c.RemoteBindPort, &c.LocalPort, &enc); err != nil {
		return Connection{}, err
	}
	if len(enc) == 0 {
		return c, nil
	}

	c.HasPassword = true
	if s.key == nil {
		return Connection{}, ErrLocked
	}
	password, err := s.key.Open(enc)
	if err != nil {
		return Connection{}, fmt.Errorf("connection %d: %w", c.ID, err)
	}
	c.Password = &password
	return c, nil
}

// List returns all stored connections ordered by label, case-insensitively.
// The id tiebreak keeps the order stable when two connections share a label.
func (s *Store) List(ctx context.Context) ([]Connection, error) {
	rows, err := s.db.QueryContext(ctx, selectColumns+` ORDER BY label COLLATE NOCASE, id`)
	if err != nil {
		return nil, fmt.Errorf("list connections: %w", err)
	}
	defer rows.Close()

	conns := []Connection{}
	for rows.Next() {
		c, err := s.scanConnection(rows)
		if err != nil {
			return nil, fmt.Errorf("scan connection: %w", err)
		}
		conns = append(conns, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list connections: %w", err)
	}
	rows.Close()

	if err := attachTags(ctx, s.db, conns); err != nil {
		return nil, fmt.Errorf("list connections: %w", err)
	}
	return conns, nil
}

// Get returns a single connection by id, or ErrNotFound.
func (s *Store) Get(ctx context.Context, id int64) (Connection, error) {
	row := s.db.QueryRowContext(ctx, selectColumns+` WHERE id = ?`, id)
	c, err := s.scanConnection(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Connection{}, fmt.Errorf("get connection %d: %w", id, ErrNotFound)
	}
	if err != nil {
		return Connection{}, fmt.Errorf("get connection %d: %w", id, err)
	}
	one := []Connection{c}
	if err := attachTags(ctx, s.db, one); err != nil {
		return Connection{}, fmt.Errorf("get connection %d: %w", id, err)
	}
	return one[0], nil
}

// passwordArg turns the write-only password into a SQL argument. An
// absent or empty password is stored as NULL, so "" never reaches a row
// and HasPassword stays honest.
func (s *Store) passwordArg(p *string) (any, error) {
	if p == nil || *p == "" {
		return nil, nil
	}
	if s.key == nil {
		return nil, ErrLocked
	}
	return s.key.Seal(*p)
}

// Create validates and inserts a new connection, returning its assigned id.
// The profile and its Tags are written in one transaction, so a bad Tag
// leaves neither behind.
func (s *Store) Create(ctx context.Context, c Connection) (int64, error) {
	if err := c.validate(); err != nil {
		return 0, err
	}
	enc, err := s.passwordArg(c.Password)
	if err != nil {
		return 0, fmt.Errorf("create connection: %w", err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("create connection: %w", err)
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx,
		`INSERT INTO connections (label, host, ssh_port, username, remote_bind_port, local_port, password_enc) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		c.Label, c.Host, c.SSHPort, c.Username, c.RemoteBindPort, c.LocalPort, enc,
	)
	if err != nil {
		return 0, fmt.Errorf("create connection: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("create connection: %w", err)
	}
	if err := setConnectionTags(ctx, tx, id, c.TagIDs, c.NewTags); err != nil {
		return 0, fmt.Errorf("create connection: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("create connection: %w", err)
	}
	return id, nil
}

// The two UPDATE statements differ only in whether they touch the
// password. Branching in Go rather than writing a CASE keeps both
// statements readable and keeps "leave it alone" from depending on SQL
// subtleties.
const (
	updateSQL = `UPDATE connections SET label = ?, host = ?, ssh_port = ?, username = ?, remote_bind_port = ?, local_port = ? WHERE id = ?`

	updateWithPasswordSQL = `UPDATE connections SET label = ?, host = ?, ssh_port = ?, username = ?, remote_bind_port = ?, local_port = ?, password_enc = ? WHERE id = ?`
)

// Update validates and persists changes to an existing connection.
// It returns ErrNotFound when no row carries the given id.
//
// A nil Password leaves the stored one untouched, which is what lets the
// edit form show an empty password field without wiping the secret. Tags,
// by contrast, are always replaced by TagIDs plus NewTags.
func (s *Store) Update(ctx context.Context, c Connection) error {
	if c.ID == 0 {
		return fmt.Errorf("id is required")
	}
	if err := c.validate(); err != nil {
		return err
	}

	query := updateSQL
	args := []any{c.Label, c.Host, c.SSHPort, c.Username, c.RemoteBindPort, c.LocalPort}
	if c.Password != nil {
		enc, err := s.passwordArg(c.Password)
		if err != nil {
			return fmt.Errorf("update connection %d: %w", c.ID, err)
		}
		query = updateWithPasswordSQL
		args = append(args, enc)
	}
	args = append(args, c.ID)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("update connection %d: %w", c.ID, err)
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("update connection %d: %w", c.ID, err)
	}
	if err := checkAffected(res, c.ID, "update"); err != nil {
		return err
	}
	if err := setConnectionTags(ctx, tx, c.ID, c.TagIDs, c.NewTags); err != nil {
		return fmt.Errorf("update connection %d: %w", c.ID, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("update connection %d: %w", c.ID, err)
	}
	return nil
}

// Delete removes a connection by id, returning ErrNotFound when it is absent.
func (s *Store) Delete(ctx context.Context, id int64) error {
	if id == 0 {
		return fmt.Errorf("id is required")
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM connections WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete connection %d: %w", id, err)
	}
	return checkAffected(res, id, "delete")
}

// VaultRecord is everything needed to check a master password and derive
// the same key again: the salt, the verifier, and the Argon2id cost the
// vault was created with.
type VaultRecord struct {
	Salt     []byte
	Verifier []byte
	Params   vault.Params
}

// Vault returns the stored vault metadata, or ErrNoVault when the master
// key has never been set.
func (s *Store) Vault(ctx context.Context) (VaultRecord, error) {
	var v VaultRecord
	row := s.db.QueryRowContext(ctx, `SELECT salt, verifier, argon_time, argon_memory, argon_threads FROM vault WHERE id = 1`)
	err := row.Scan(&v.Salt, &v.Verifier, &v.Params.Time, &v.Params.Memory, &v.Params.Threads)
	if errors.Is(err, sql.ErrNoRows) {
		return VaultRecord{}, ErrNoVault
	}
	if err != nil {
		return VaultRecord{}, fmt.Errorf("read vault: %w", err)
	}
	return v, nil
}

// SetVault stores the vault metadata, replacing any previous one.
func (s *Store) SetVault(ctx context.Context, v VaultRecord) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT OR REPLACE INTO vault (id, salt, verifier, argon_time, argon_memory, argon_threads) VALUES (1, ?, ?, ?, ?, ?)`,
		v.Salt, v.Verifier, v.Params.Time, v.Params.Memory, v.Params.Threads,
	)
	if err != nil {
		return fmt.Errorf("write vault: %w", err)
	}
	return nil
}

// ResetVault forgets the master key and every secret encrypted under it.
// The connection profiles survive: their passwords are unrecoverable
// without the key anyway, and re-entering host and port details would be
// a pointless second loss.
//
// Both statements run in one transaction so a crash cannot leave
// ciphertext behind that nothing can ever decrypt.
func (s *Store) ResetVault(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("reset vault: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `UPDATE connections SET password_enc = NULL`); err != nil {
		return fmt.Errorf("reset vault: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM vault`); err != nil {
		return fmt.Errorf("reset vault: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("reset vault: %w", err)
	}

	s.Lock()
	return nil
}

// ExportData returns every connection with its password stripped, for
// writing to a portable file. It shares List's ordering so an export is
// reproducible.
func (s *Store) ExportData(ctx context.Context) ([]Connection, error) {
	conns, err := s.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("export data: %w", err)
	}
	for i, c := range conns {
		conns[i] = c.Redacted()
	}
	return conns, nil
}

// ImportData creates one connection per entry. Any password on an entry is
// dropped first: import is meant to restore hosts and ports, never to
// smuggle a secret in through a hand-edited file. Tags are matched by
// label, since ids from another database mean nothing here: an exported
// Tag joins the local Tag of the same name, or is created. It stops at the
// first error, leaving whatever was already created in place.
func (s *Store) ImportData(ctx context.Context, conns []Connection) error {
	for i, c := range conns {
		c.ID = 0
		c.Password = nil
		c.TagIDs = nil
		c.NewTags = append(c.NewTags, c.Tags...)
		c.Tags = nil
		if _, err := s.Create(ctx, c); err != nil {
			return fmt.Errorf("import connection %d (%s): %w", i, c.Label, err)
		}
	}
	return nil
}

func checkAffected(res sql.Result, id int64, op string) error {
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s connection %d: %w", op, id, err)
	}
	if n == 0 {
		return fmt.Errorf("%s connection %d: %w", op, id, ErrNotFound)
	}
	return nil
}
