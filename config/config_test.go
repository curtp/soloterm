package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad_CreatesDefaultFileWithPreviewOff(t *testing.T) {
	dir := t.TempDir()

	cfg, err := new(Config).Load(dir)

	require.NoError(t, err)
	assert.False(t, cfg.StartInPreview)
	data, err := os.ReadFile(filepath.Join(dir, CONFIG_FILE_NAME))
	require.NoError(t, err)
	assert.Contains(t, string(data), "\nstart_in_preview: false\n", "The setting should be there for users to find")
}

func TestLoad_StartInPreview(t *testing.T) {
	const existing = "tag_types:\n  - label: NPC\n    template: \"[N: | ]\"\n"
	tests := []struct {
		name     string
		setting  string
		expected bool
	}{
		{"missing from an older file", "", false},
		{"off", "start_in_preview: false\n", false},
		{"on", "start_in_preview: true\n", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, CONFIG_FILE_NAME), []byte(existing+tt.setting), 0644))

			cfg, err := new(Config).Load(dir)

			require.NoError(t, err)
			assert.Equal(t, tt.expected, cfg.StartInPreview)
		})
	}
}
