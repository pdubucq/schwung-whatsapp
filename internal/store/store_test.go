package store

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	wastore "go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/types"
)

func TestModuleDirUsesSchwungModuleDir(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SCHWUNG_MODULE_DIR", dir)

	got, err := ModuleDir()
	if err != nil {
		t.Fatalf("ModuleDir: %v", err)
	}
	if want := filepath.Clean(dir); got != want {
		t.Fatalf("ModuleDir() = %q, want %q", got, want)
	}
	if want := filepath.Join(dir, SessionFileName); SessionPath(got) != want {
		t.Fatalf("SessionPath() = %q, want %q", SessionPath(got), want)
	}
}

func TestModuleDirFallsBackToExecutableDir(t *testing.T) {
	t.Setenv("SCHWUNG_MODULE_DIR", "")

	got, err := ModuleDir()
	if err != nil {
		t.Fatalf("ModuleDir: %v", err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Skipf("os.Executable unavailable: %v", err)
	}
	want, err := filepath.EvalSymlinks(filepath.Dir(exe))
	if err != nil {
		t.Skipf("cannot resolve executable dir: %v", err)
	}
	gotResolved, err := filepath.EvalSymlinks(got)
	if err != nil {
		t.Fatalf("cannot resolve ModuleDir result: %v", err)
	}
	if gotResolved != want {
		t.Fatalf("ModuleDir() = %q, want %q", gotResolved, want)
	}
}

func TestOpenCreatesSessionFileWithTightPermissions(t *testing.T) {
	dir := t.TempDir()
	ctx := context.Background()

	st, err := Open(ctx, dir, nil)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if want := filepath.Join(dir, SessionFileName); st.Path() != want {
		t.Fatalf("Path() = %q, want %q", st.Path(), want)
	}
	info, err := os.Stat(st.Path())
	if err != nil {
		t.Fatalf("session file not created: %v", err)
	}
	if info.Size() == 0 {
		t.Errorf("session file is empty after upgrade")
	}
	if runtime.GOOS != "windows" {
		if perm := info.Mode().Perm(); perm != 0o600 {
			t.Errorf("session file mode = %o, want 600", perm)
		}
	}

	device, err := st.Device(ctx)
	if err != nil {
		t.Fatalf("Device: %v", err)
	}
	if device.ID != nil {
		t.Errorf("fresh session reports linked device %v", device.ID)
	}
	if device.NoiseKey == nil || device.IdentityKey == nil || device.SignedPreKey == nil {
		t.Errorf("fresh device is missing its key material")
	}
	if err := st.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened, err := Open(ctx, dir, nil)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer reopened.Close()
	device, err = reopened.Device(ctx)
	if err != nil {
		t.Fatalf("Device after reopen: %v", err)
	}
	if device.ID != nil {
		t.Errorf("reopened session reports linked device %v", device.ID)
	}
}

func TestOpenRejectsEmptyModuleDir(t *testing.T) {
	if _, err := Open(context.Background(), "", nil); err == nil {
		t.Fatal("Open with empty module dir succeeded, want error")
	}
}

// nilAppState satisfies AppStateStore by embedding a nil interface; only the
// overridden GetAppStateVersion is ever called in this test.
type nilAppState struct {
	wastore.AppStateStore
}

func TestDeviceDataIsMinimized(t *testing.T) {
	ctx := context.Background()
	st, err := Open(ctx, t.TempDir(), nil)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer st.Close()

	device, err := st.Device(ctx)
	if err != nil {
		t.Fatalf("Device: %v", err)
	}
	if _, ok := device.Contacts.(discardContacts); !ok {
		t.Fatalf("Contacts store = %T, want discardContacts", device.Contacts)
	}

	contact := types.NewJID("491700000000", types.DefaultUserServer)
	if err := device.Contacts.PutAllContactNames(ctx, []wastore.ContactEntry{{JID: contact, FullName: "Someone"}}); err != nil {
		t.Errorf("PutAllContactNames returned %v", err)
	}
	if changed, _, err := device.Contacts.PutPushName(ctx, contact, "Someone"); err != nil || changed {
		t.Errorf("PutPushName = (%v, %v), want (false, nil)", changed, err)
	}
	if all, err := device.Contacts.GetAllContacts(ctx); err != nil || len(all) != 0 {
		t.Errorf("GetAllContacts = (%d entries, %v), want empty, nil", len(all), err)
	}

	// A device loaded from an existing session has a live AppState store,
	// which must be replaced by the disabled wrapper.
	saved := &wastore.Device{AppState: nilAppState{}}
	MinimizeDeviceData(saved)
	if _, ok := saved.AppState.(appStateSyncDisabled); !ok {
		t.Fatalf("AppState store = %T, want appStateSyncDisabled", saved.AppState)
	}
	if _, _, err := saved.AppState.GetAppStateVersion(ctx, "regular"); !errors.Is(err, ErrAppStateSyncDisabled) {
		t.Errorf("GetAppStateVersion error = %v, want ErrAppStateSyncDisabled", err)
	}
}

func TestPruneSessionDataRemovesSyncedRows(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open(sqliteDriver, dsn(filepath.Join(t.TempDir(), "prune.db")))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	pruned := []string{
		"whatsmeow_contacts",
		"whatsmeow_chat_settings",
		"whatsmeow_message_secrets",
		"whatsmeow_privacy_tokens",
		"whatsmeow_nct_salt",
		"whatsmeow_app_state_mutation_macs",
		"whatsmeow_app_state_version",
		"whatsmeow_app_state_sync_keys",
	}
	for _, table := range pruned {
		if _, err := db.ExecContext(ctx, "CREATE TABLE "+table+" (v INTEGER)"); err != nil {
			t.Fatal(err)
		}
		if _, err := db.ExecContext(ctx, "INSERT INTO "+table+" VALUES (1)"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.ExecContext(ctx, "CREATE TABLE keep_me (v INTEGER)"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO keep_me VALUES (1)"); err != nil {
		t.Fatal(err)
	}

	if err := pruneSessionData(ctx, db); err != nil {
		t.Fatalf("pruneSessionData: %v", err)
	}

	for _, table := range pruned {
		var n int
		if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Errorf("%s still has %d rows after prune", table, n)
		}
	}
	var kept int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM keep_me").Scan(&kept); err != nil {
		t.Fatal(err)
	}
	if kept != 1 {
		t.Errorf("keep_me has %d rows, want 1", kept)
	}
}
