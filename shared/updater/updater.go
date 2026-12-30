// Package updater checks GitHub for newer releases of soloterm.
package updater

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	latestReleaseAPI = "https://api.github.com/repos/curtp/soloterm/releases/latest"
	releasesPage     = "https://github.com/curtp/soloterm/releases"
)

// Release describes a published version of the app.
type Release struct {
	Version string // without the leading "v"
	URL     string // page where the release can be downloaded
}

// Checker looks up the latest published release.
type Checker struct {
	apiURL string
	client *http.Client
}

// NewChecker returns a Checker for the official soloterm releases.
func NewChecker() *Checker {
	return &Checker{
		apiURL: latestReleaseAPI,
		client: &http.Client{Timeout: 5 * time.Second},
	}
}

// NewerRelease returns the latest release if it is newer than currentVersion,
// or nil if currentVersion is up to date.
func (c *Checker) NewerRelease(currentVersion string) (*Release, error) {
	current, err := parseVersion(currentVersion)
	if err != nil {
		return nil, err
	}

	tagName, err := c.latestTag()
	if err != nil {
		return nil, err
	}
	latest, err := parseVersion(tagName)
	if err != nil {
		return nil, err
	}

	if slices.Compare(latest, current) <= 0 {
		return nil, nil
	}
	return &Release{Version: strings.TrimPrefix(tagName, "v"), URL: releasesPage}, nil
}

// latestTag fetches the tag name of the latest release.
func (c *Checker) latestTag() (string, error) {
	resp, err := c.client.Get(c.apiURL)
	if err != nil {
		return "", fmt.Errorf("update check failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("update check returned status %d", resp.StatusCode)
	}

	var release struct {
		TagName string `json:"tag_name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return "", fmt.Errorf("update check parse error: %w", err)
	}
	return release.TagName, nil
}

// parseVersion splits a version such as "v1.2.4.1" into its numeric parts.
// Versions may have any number of parts, which semver libraries don't allow.
// Trailing zeros are dropped so that 1.2 and 1.2.0 are equal.
func parseVersion(version string) ([]uint64, error) {
	var parts []uint64
	for _, s := range strings.Split(strings.TrimPrefix(version, "v"), ".") {
		n, err := strconv.ParseUint(s, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid version %q", version)
		}
		parts = append(parts, n)
	}
	for len(parts) > 0 && parts[len(parts)-1] == 0 {
		parts = parts[:len(parts)-1]
	}
	return parts, nil
}
