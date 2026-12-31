package browser

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCommand(t *testing.T) {
	const url = "https://example.com/pc?a=1&b=2"
	tests := []struct {
		name     string
		goos     string
		env      map[string]string
		expected []string // nil when there's no browser
	}{
		{"macOS", "darwin", nil, []string{"open", url}},
		{"Windows", "windows", nil, []string{"rundll32", "url.dll,FileProtocolHandler", url}},
		{"Linux with X11", "linux", map[string]string{"DISPLAY": ":0"}, []string{"xdg-open", url}},
		{"Linux with Wayland", "linux", map[string]string{"WAYLAND_DISPLAY": "wayland-0"}, []string{"xdg-open", url}},
		{"Linux without a desktop", "linux", nil, nil},
		{"over SSH", "darwin", map[string]string{"SSH_CONNECTION": "10.0.0.1 1 10.0.0.2 22"}, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd, err := command(tt.goos, func(key string) string { return tt.env[key] }, url)

			if tt.expected == nil {
				assert.ErrorIs(t, err, errNoBrowser)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.expected, cmd.Args)
		})
	}
}

func TestOpen(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses shell scripts to stand in for the system's command")
	}
	tests := []struct {
		name   string
		script string
		fails  bool
	}{
		{"opens", "exit 0", false},
		{"fails to open", "exit 3", true},
		{"keeps running with the browser", "exec sleep 5", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, name := range []string{"open", "xdg-open"} {
				require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+tt.script+"\n"), 0755))
			}
			t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
			t.Setenv("DISPLAY", ":0")
			t.Setenv("SSH_CONNECTION", "")

			assert.Equal(t, tt.fails, Open("https://example.com") != nil)
		})
	}
}
