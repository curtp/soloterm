package updater

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestChecker returns a Checker pointed at a fake GitHub which sends the given response.
func newTestChecker(t *testing.T, status int, body string) *Checker {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return &Checker{apiURL: server.URL, client: server.Client()}
}

func TestNewerRelease_ComparesVersions(t *testing.T) {
	tests := []struct {
		name    string
		current string
		latest  string
		newer   bool
	}{
		{"same version", "1.2.5", "v1.2.5", false},
		{"release is newer", "1.2.5", "v1.2.6", true},
		{"running build is ahead of the release", "1.2.5", "v1.2.4.1", false},
		{"fourth part is newer", "1.2.4", "v1.2.4.1", true},
		{"fourth part is older", "1.2.4.1", "v1.2.4", false},
		{"compares numerically, not alphabetically", "1.2.9", "v1.2.10", true},
		{"major version wins", "1.9.9", "v2.0.0", true},
		{"trailing zeros are ignored", "1.2", "v1.2.0", false},
		{"tag without a v", "1.2.5", "1.2.6", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checker := newTestChecker(t, http.StatusOK, `{"tag_name":"`+tt.latest+`"}`)

			release, err := checker.NewerRelease(tt.current)

			require.NoError(t, err)
			assert.Equal(t, tt.newer, release != nil)
		})
	}
}

func TestNewerRelease_DescribesRelease(t *testing.T) {
	checker := newTestChecker(t, http.StatusOK, `{"tag_name":"v1.2.6"}`)

	release, err := checker.NewerRelease("1.2.5")

	require.NoError(t, err)
	assert.Equal(t, &Release{Version: "1.2.6", URL: releasesPage}, release)
}

func TestNewerRelease_Errors(t *testing.T) {
	tests := []struct {
		name    string
		current string
		status  int
		body    string
	}{
		{"error status", "1.2.5", http.StatusForbidden, `{}`},
		{"malformed response", "1.2.5", http.StatusOK, `not json`},
		{"missing tag", "1.2.5", http.StatusOK, `{}`},
		{"non-numeric tag", "1.2.5", http.StatusOK, `{"tag_name":"nightly"}`},
		{"invalid current version", "dev", http.StatusOK, `{"tag_name":"v1.2.6"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checker := newTestChecker(t, tt.status, tt.body)

			release, err := checker.NewerRelease(tt.current)

			assert.Error(t, err)
			assert.Nil(t, release)
		})
	}
}

func TestNewerRelease_ServerUnreachable(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()
	checker := &Checker{apiURL: server.URL, client: http.DefaultClient}

	release, err := checker.NewerRelease("1.2.5")

	assert.Error(t, err)
	assert.Nil(t, release)
}
