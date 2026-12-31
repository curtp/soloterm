package database

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetup_NewDatabaseIsPrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows doesn't use these permissions")
	}
	path := filepath.Join(t.TempDir(), "soloterm.db")

	db, err := Setup(path)
	require.NoError(t, err)
	defer db.Connection.Close()
	_, err = db.Connection.Exec("CREATE TABLE t (id INTEGER)")
	require.NoError(t, err)

	files, err := filepath.Glob(path + "*") // includes the files SQLite keeps beside it
	require.NoError(t, err)
	require.NotEmpty(t, files)
	for _, file := range files {
		info, err := os.Stat(file)
		require.NoError(t, err)
		assert.Equal(t, os.FileMode(0600), info.Mode().Perm(), file)
	}
}

func TestSetup_KeepsExistingDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "soloterm.db")
	db, err := Setup(path)
	require.NoError(t, err)
	_, err = db.Connection.Exec("CREATE TABLE t (id INTEGER); INSERT INTO t VALUES (7)")
	require.NoError(t, err)
	require.NoError(t, db.Connection.Close())
	require.NoError(t, os.Chmod(path, 0640))

	db, err = Setup(path)
	require.NoError(t, err)
	defer db.Connection.Close()

	var id int
	require.NoError(t, db.Connection.Get(&id, "SELECT id FROM t"))
	assert.Equal(t, 7, id)
	info, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0640), info.Mode().Perm(), "Permissions the user chose are left alone")
}

func TestSetup_ExplainsMissingFolder(t *testing.T) {
	_, err := Setup(filepath.Join(t.TempDir(), "missing", "soloterm.db"))

	require.Error(t, err)
	assert.ErrorIs(t, err, os.ErrNotExist)
}
