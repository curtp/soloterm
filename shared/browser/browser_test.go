package browser

import (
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
