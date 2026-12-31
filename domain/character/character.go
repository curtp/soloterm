// Package character provides core character and attribute domain logic, validation, and persistence.
package character

import (
	"regexp"
	"soloterm/shared/validation"
	"strings"
	"time"
	"unicode"
)

const (
	MinNameLength     = 1
	MaxNameLength     = 50
	MinSystemLength   = 1
	MaxSystemLength   = 50
	MinRoleLength     = 1
	MaxRoleLength     = 50
	MinSpeciesLength  = 1
	MaxSpeciesLength  = 50
	MaxSheetURLLength = 500
)

var webAddressRegex = regexp.MustCompile(`^https?://[^/]`)

// Character represents a character in the system
type Character struct {
	ID        int64     `db:"id"`
	Name      string    `db:"name"`
	System    string    `db:"system"`
	Role      string    `db:"role"`
	Species   string    `db:"species"`
	SheetURL  string    `db:"sheet_url"` // optional link to the complete character sheet
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

func NewCharacter(name string, system string, role string, species string) (*Character, error) {
	character := &Character{
		ID:      0,
		Name:    name,
		System:  system,
		Role:    role,
		Species: species,
	}

	return character, nil
}

func (c *Character) Validate() *validation.Validator {
	v := validation.NewValidator()
	v.Check("name", c.Name != "", "is required")
	v.Check("name", len(c.Name) >= MinNameLength && len(c.Name) <= MaxNameLength, "must be between %d and %d characters", MinNameLength, MaxNameLength)
	v.Check("system", c.System != "", "is required")
	v.Check("system", len(c.System) >= MinSystemLength && len(c.System) <= MaxSystemLength, "must be between %d and %d characters", MinSystemLength, MaxSystemLength)
	v.Check("role", c.Role != "", "is required")
	v.Check("role", len(c.Role) >= MinRoleLength && len(c.Role) <= MaxRoleLength, "must be between %d and %d characters", MinRoleLength, MaxRoleLength)
	v.Check("species", c.Species != "", "is required")
	v.Check("species", len(c.Species) >= MinSpeciesLength && len(c.Species) <= MaxSpeciesLength, "must be between %d and %d characters", MinSpeciesLength, MaxSpeciesLength)
	v.Check("full sheet", c.SheetURL == "" || webAddressRegex.MatchString(c.SheetURL), "must start with http:// or https://")
	v.Check("full sheet", !strings.ContainsFunc(c.SheetURL, isSpaceOrControl), "cannot contain spaces")
	v.Check("full sheet", len(c.SheetURL) <= MaxSheetURLLength, "must be at most %d characters", MaxSheetURLLength)

	return v
}

func isSpaceOrControl(r rune) bool {
	return unicode.IsSpace(r) || unicode.IsControl(r)
}
