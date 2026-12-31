package character

import (
	"testing"

	"soloterm/database"
	testhelper "soloterm/shared/testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMigrate_AddsSheetURLToExistingCharacters(t *testing.T) {
	db := testhelper.SetupTestDB(t)
	defer testhelper.TeardownTestDB(t, db)

	// A character saved before the column existed
	require.NoError(t, database.RemoveColumn(db.Connection, "characters", "sheet_url"))
	_, err := db.Connection.Exec(`INSERT INTO characters (name, system, role, species, created_at, updated_at)
		VALUES ('Kimura', 'NuSR', 'Cleric', 'Human', datetime('now'), datetime('now'))`)
	require.NoError(t, err)

	// Runs each time the app starts
	require.NoError(t, Migrate(db))
	require.NoError(t, Migrate(db))

	repo := NewRepository(db)
	chars, err := repo.GetAll()
	require.NoError(t, err)
	require.Len(t, chars, 1)
	assert.Equal(t, "Kimura", chars[0].Name)
	assert.Empty(t, chars[0].SheetURL)

	chars[0].SheetURL = "https://example.com/193"
	require.NoError(t, repo.Save(chars[0]))
	saved, err := repo.GetByID(chars[0].ID)
	require.NoError(t, err)
	assert.Equal(t, "https://example.com/193", saved.SheetURL)
}

func TestRepository_WorksWithDatabaseFromNewerVersion(t *testing.T) {
	db := testhelper.SetupTestDB(t)
	defer testhelper.TeardownTestDB(t, db)
	repo := NewRepository(db)
	character, _ := NewCharacter("Kimura", "NuSR", "Cleric", "Human")
	require.NoError(t, repo.Save(character))

	// A newer version adds a column and saves something in it
	fromFuture := "'keep me'"
	require.NoError(t, database.AddColumn(db.Connection, "characters", "from_future", "TEXT", true, &fromFuture))

	chars, err := repo.GetAll()
	require.NoError(t, err)
	require.Len(t, chars, 1)
	chars[0].Name = "Kimura II"
	require.NoError(t, repo.Save(chars[0]))

	saved, err := repo.GetByID(character.ID)
	require.NoError(t, err)
	assert.Equal(t, "Kimura II", saved.Name)
	var kept string
	require.NoError(t, db.Connection.Get(&kept, "SELECT from_future FROM characters"))
	assert.Equal(t, "keep me", kept, "Data from the newer version should be left alone")
}
