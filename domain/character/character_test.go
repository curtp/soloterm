package character

import (
	"strings"
	"testing"
)

func TestCharacter_Validation(t *testing.T) {
	testCases := []struct {
		testName   string
		name       string
		system     string
		role       string
		species    string
		shouldPass bool
	}{
		{
			testName:   "valid name",
			name:       "Frank",
			role:       "Fighter",
			species:    "Human",
			system:     "Some System",
			shouldPass: true,
		},
		{
			testName:   "empty name",
			name:       "",
			system:     "Some System",
			role:       "Fighter",
			species:    "Human",
			shouldPass: false,
		},
		{
			testName:   "min length name",
			name:       "A",
			role:       "Fighter",
			species:    "Human",
			system:     "Some System",
			shouldPass: true,
		},
		{
			testName:   "max length name",
			name:       strings.Repeat("a", MaxNameLength),
			system:     "Some System",
			role:       "Fighter",
			species:    "Human",
			shouldPass: true,
		},
		{
			testName:   "too long name",
			name:       strings.Repeat("a", MaxNameLength+1),
			system:     "Some System",
			role:       "Fighter",
			species:    "Human",
			shouldPass: false,
		},
		{
			testName:   "empty system",
			name:       "Frank",
			system:     "",
			role:       "Fighter",
			species:    "Human",
			shouldPass: false,
		},
		{
			testName:   "min length system",
			name:       "Frank",
			system:     strings.Repeat("a", MinSystemLength),
			role:       "Fighter",
			species:    "Human",
			shouldPass: true,
		},
		{
			testName:   "max length system",
			name:       "frank",
			system:     strings.Repeat("a", MaxSystemLength),
			role:       "Fighter",
			species:    "Human",
			shouldPass: true,
		},
		{
			testName:   "too long system",
			name:       "frank",
			system:     strings.Repeat("a", MaxSystemLength+1),
			role:       "Fighter",
			species:    "Human",
			shouldPass: false,
		},
		{
			testName:   "empty role",
			name:       "Frank",
			system:     "FlexD6",
			role:       "",
			species:    "Human",
			shouldPass: false,
		},
		{
			testName:   "min length role",
			name:       "Frank",
			system:     "FlexD6",
			role:       strings.Repeat("a", MinRoleLength),
			species:    "Human",
			shouldPass: true,
		},
		{
			testName:   "max length role",
			name:       "frank",
			system:     "FlexD6",
			role:       strings.Repeat("a", MaxRoleLength),
			species:    "Human",
			shouldPass: true,
		},
		{
			testName:   "too long role",
			name:       "frank",
			system:     "FlexD6",
			role:       strings.Repeat("a", MaxRoleLength+1),
			species:    "Human",
			shouldPass: false,
		},
		{
			testName:   "empty species",
			name:       "Frank",
			system:     "FlexD6",
			role:       "Fighter",
			species:    "",
			shouldPass: false,
		},
		{
			testName:   "min length species",
			name:       "Frank",
			system:     "FlexD6",
			role:       "Fighter",
			species:    strings.Repeat("a", MinSpeciesLength),
			shouldPass: true,
		},
		{
			testName:   "max length species",
			name:       "frank",
			system:     "FlexD6",
			role:       "Fighter",
			species:    strings.Repeat("a", MaxSpeciesLength),
			shouldPass: true,
		},
		{
			testName:   "too long species",
			name:       "frank",
			system:     "FlexD6",
			role:       "Fighter",
			species:    strings.Repeat("a", MaxSpeciesLength+1),
			shouldPass: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			character := &Character{
				Name:    tc.name,
				System:  tc.system,
				Role:    tc.role,
				Species: tc.species,
			}

			v := character.Validate()

			if tc.shouldPass {
				if v.HasErrors() {
					t.Errorf("Expected no validation error, got: %v", v.Errors)
				}
			} else {
				if !v.HasErrors() {
					t.Error("Expected a validation error, but didn't find one.")
				}
			}
		})
	}
}

func TestCharacter_AttributeValidation(t *testing.T) {
	testCases := []struct {
		testName     string
		character_id int64
		name         string
		value        string
		shouldPass   bool
	}{
		{
			testName:     "valid attribute",
			character_id: 1,
			name:         "Health",
			value:        "10",
			shouldPass:   true,
		},
		{
			testName:     "missing character id",
			character_id: 0,
			name:         "Health",
			value:        "10",
			shouldPass:   false,
		},
		{
			testName:     "missing name",
			character_id: 1,
			name:         "",
			value:        "10",
			shouldPass:   false,
		},
		{
			testName:     "min length name",
			character_id: 1,
			name:         strings.Repeat("a", MinAttributeNameLength),
			value:        "10",
			shouldPass:   true,
		},
		{
			testName:     "max length name",
			character_id: 1,
			name:         strings.Repeat("a", MaxNameLength),
			value:        "10",
			shouldPass:   true,
		},
		{
			testName:     "too long name",
			character_id: 1,
			name:         strings.Repeat("a", MaxNameLength+1),
			value:        "10",
			shouldPass:   false,
		},
		{
			testName:     "missing value",
			character_id: 1,
			name:         "frank",
			value:        "",
			shouldPass:   true,
		},
		{
			testName:     "min length value",
			character_id: 1,
			name:         "frank",
			value:        strings.Repeat("a", MinAttributeValueLength),
			shouldPass:   true,
		},
		{
			testName:     "min length value",
			character_id: 1,
			name:         "frank",
			value:        strings.Repeat("a", MaxAttributeValueLength),
			shouldPass:   true,
		},
		{
			testName:     "too long name",
			character_id: 1,
			name:         "frank",
			value:        strings.Repeat("a", MaxAttributeValueLength+1),
			shouldPass:   false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			attribute := &Attribute{
				CharacterID: tc.character_id,
				Name:        tc.name,
				Value:       tc.value,
			}

			v := attribute.Validate()

			if tc.shouldPass {
				if v.HasErrors() {
					t.Errorf("Expected no validation error, got: %v", v.Errors)
				}
			} else {
				if !v.HasErrors() {
					t.Error("Expected a validation error, but didn't find one.")
				}
			}
		})
	}
}

func TestCharacter_SheetURLValidation(t *testing.T) {
	const prefix = "https://example.com/"
	testCases := []struct {
		testName   string
		sheetURL   string
		shouldPass bool
	}{
		{"blank", "", true},
		{"https", "https://play.squidhead.games/characters/193", true},
		{"http", "http://localhost:3000/characters/193", true},
		{"percent sign", "https://example.com/100%", true},
		{"max length", prefix + strings.Repeat("a", MaxSheetURLLength-len(prefix)), true},
		{"over max length", prefix + strings.Repeat("a", MaxSheetURLLength-len(prefix)+1), false},
		{"no scheme", "play.squidhead.games/characters/193", false},
		{"no host", "https://", false},
		{"space in the address", "https://example.com/my sheet", false},
		{"terminal control character", "https://example.com/\x1b[2J", false},
		{"a local file", "file:///etc/passwd", false},
		{"a command option", "-a Calculator", false},
	}

	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			character, _ := NewCharacter("Kimura", "NuSR", "Cleric", "Human")
			character.SheetURL = tc.sheetURL

			if passed := !character.Validate().HasErrors(); passed != tc.shouldPass {
				t.Errorf("Expected valid to be %t, got %t", tc.shouldPass, passed)
			}
		})
	}
}
