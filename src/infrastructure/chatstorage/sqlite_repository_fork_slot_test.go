package chatstorage

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/aldinokemal/go-whatsapp-web-multidevice/pkg/sqlite"
	"github.com/stretchr/testify/require"
)

// A database migrated by the Everium fork used version 44 for its own Chatwoot
// column. Upgrading must still create poll_definitions and reach the latest version.
func TestInitializeSchemaRepairsEveriumForkSlot44(t *testing.T) {
	db, err := sql.Open(sqlite.DriverName, filepath.Join(t.TempDir(), "chatstorage.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	repo := &SQLiteRepository{db: db}

	migrations := repo.getMigrations()
	_, err = repo.getSchemaVersion()
	require.NoError(t, err)
	for i := 0; i < everiumForkSlot44-1; i++ {
		require.NoError(t, repo.runMigration(migrations[i], i+1))
	}
	require.NoError(t, repo.runMigration(`ALTER TABLE chatwoot_message_links ADD COLUMN is_view_once_placeholder BOOLEAN DEFAULT FALSE`, everiumForkSlot44))

	require.NoError(t, repo.InitializeSchema())

	version, err := repo.getSchemaVersion()
	require.NoError(t, err)
	require.Equal(t, len(migrations), version)
	_, err = db.Exec(`INSERT INTO poll_definitions (device_id, chat_jid, poll_message_id) VALUES ('d', 'c', 'p')`)
	require.NoError(t, err)

	// Running again is a no-op.
	require.NoError(t, repo.InitializeSchema())
}

func TestInitializeSchemaLeavesUpstreamDatabaseAlone(t *testing.T) {
	repo := newTestSQLiteRepository(t)
	before, err := repo.getSchemaVersion()
	require.NoError(t, err)
	got, err := repo.repairEveriumForkSlot44(before)
	require.NoError(t, err)
	require.Equal(t, before, got)
}
