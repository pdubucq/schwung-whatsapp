// Package store wires whatsmeow's sqlstore to a SQLite file inside the
// module directory.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"

	wastore "go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/store/sqlstore"
	waLog "go.mau.fi/whatsmeow/util/log"
	_ "modernc.org/sqlite"
)

const (
	// SessionFileName is the linked-device session stored in the module folder.
	SessionFileName = "wa-session.db"

	// sqliteDriver is the database/sql driver registered by modernc.org/sqlite.
	sqliteDriver = "sqlite"
	// sqliteDialect is what whatsmeow's dbutil expects for SQLite.
	sqliteDialect = "sqlite3"
)

// ModuleDir resolves the module directory. Services get no HOME; the manager
// passes SCHWUNG_MODULE_DIR. For manual runs we fall back to the directory of
// the running executable.
func ModuleDir() (string, error) {
	if dir := os.Getenv("SCHWUNG_MODULE_DIR"); dir != "" {
		return filepath.Clean(dir), nil
	}
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("SCHWUNG_MODULE_DIR is not set and executable path is unavailable: %w", err)
	}
	return filepath.Dir(exe), nil
}

// SessionPath returns the SQLite session file path for a module directory.
func SessionPath(moduleDir string) string {
	return filepath.Join(moduleDir, SessionFileName)
}

// Store owns the whatsmeow device container backed by the session file.
type Store struct {
	container *sqlstore.Container
	path      string
}

// Open opens (creating if needed) the session database for moduleDir. The
// session file is created with mode 0600.
func Open(ctx context.Context, moduleDir string, log waLog.Logger) (*Store, error) {
	if moduleDir == "" {
		return nil, errors.New("module directory is empty")
	}
	path := SessionPath(moduleDir)

	// Pre-create the file so it never exists with looser permissions than 0600.
	// OpenFile's mode is filtered by the umask, so chmod explicitly afterwards.
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("create session database: %w", err)
	}
	if err := f.Close(); err != nil {
		return nil, fmt.Errorf("create session database: %w", err)
	}
	if err := os.Chmod(path, 0o600); err != nil {
		return nil, fmt.Errorf("secure session database: %w", err)
	}

	db, err := sql.Open(sqliteDriver, dsn(path))
	if err != nil {
		return nil, fmt.Errorf("open session database: %w", err)
	}
	container := sqlstore.NewWithDB(db, sqliteDialect, log)
	if err := container.Upgrade(ctx); err != nil {
		_ = container.Close()
		return nil, fmt.Errorf("upgrade session database: %w", err)
	}
	// Older sessions may already contain synced contacts, message secrets and
	// app-state bookkeeping; drop them so no unnecessary data stays on disk.
	if err := pruneSessionData(ctx, db); err != nil {
		_ = container.Close()
		return nil, err
	}
	return &Store{container: container, path: path}, nil
}

// Device returns the linked device, or a fresh unlinked device when the
// session file has never been paired. Contact storage and app-state sync are
// minimized before the device is handed to whatsmeow.
func (s *Store) Device(ctx context.Context) (*wastore.Device, error) {
	device, err := s.container.GetFirstDevice(ctx)
	if err != nil {
		return nil, fmt.Errorf("load device: %w", err)
	}
	MinimizeDeviceData(device)
	return device, nil
}

// pruneSessionData deletes synced data this tool does not use (contact names,
// message secrets, privacy tokens, app-state versions and mutation MACs) and
// reclaims the freed space.
func pruneSessionData(ctx context.Context, db *sql.DB) error {
	tables := []string{
		"whatsmeow_contacts",
		"whatsmeow_chat_settings",
		"whatsmeow_message_secrets",
		"whatsmeow_privacy_tokens",
		"whatsmeow_nct_salt",
		"whatsmeow_app_state_mutation_macs",
		"whatsmeow_app_state_version",
		"whatsmeow_app_state_sync_keys",
	}
	removed := false
	for _, table := range tables {
		res, err := db.ExecContext(ctx, "DELETE FROM "+table)
		if err != nil {
			return fmt.Errorf("clear %s: %w", table, err)
		}
		if n, err := res.RowsAffected(); err == nil && n > 0 {
			removed = true
		}
	}
	if removed {
		if _, err := db.ExecContext(ctx, "VACUUM"); err != nil {
			return fmt.Errorf("vacuum session database: %w", err)
		}
	}
	return nil
}

// Path is the resolved session file path.
func (s *Store) Path() string {
	return s.path
}

// Close closes the underlying database.
func (s *Store) Close() error {
	return s.container.Close()
}

// dsn builds a modernc.org/sqlite connection string for path. The file URI
// form is needed because connection pragmas are passed as query parameters.
func dsn(path string) string {
	slash := filepath.ToSlash(path)
	if runtime.GOOS == "windows" && len(slash) >= 2 && slash[1] == ':' {
		slash = "/" + slash
	}
	u := url.URL{Scheme: "file", Path: slash}
	q := u.Query()
	q.Add("_pragma", "foreign_keys(1)")
	q.Add("_pragma", "busy_timeout(5000)")
	u.RawQuery = q.Encode()
	return u.String()
}
