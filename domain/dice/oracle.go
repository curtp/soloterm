package dice

import (
	"fmt"
	"math/rand"
	"regexp"
	"strconv"
	"strings"
)

var listWeightRegex = regexp.MustCompile(`^(.+?)\s*\((\d+)\)$`)
var placeholderRegex = regexp.MustCompile(`\[([^\[\]]+)\]`)

// buildPool expands a slice of entries (which may include weight suffixes like
// "Torso (2)") into a weighted pool ready for random selection.
func buildPool(entries []string) []string {
	var pool []string
	for _, entry := range entries {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		weight := 1
		if m := listWeightRegex.FindStringSubmatch(entry); m != nil {
			if w, err := strconv.Atoi(m[2]); err == nil && w > 0 {
				weight = w
				entry = strings.TrimSpace(m[1])
			}
		}
		for range weight {
			pool = append(pool, entry)
		}
	}
	return pool
}

// OracleLookup is implemented by any type that can resolve oracle names to entry lists.
type OracleLookup interface {
	Lookup(name string) ([]string, bool)
}

// resolveEntry replaces [Table Name] placeholders in an oracle entry by rolling
// on the named tables. Each matched placeholder is wrapped in one set of brackets
// regardless of how many sub-table hops it takes to resolve. Unknown placeholder
// names are left as-is.
func resolveEntry(entry string, lookup OracleLookup, depth int) string {
	if depth == 0 || lookup == nil {
		return entry
	}
	return placeholderRegex.ReplaceAllStringFunc(entry, func(match string) string {
		name := strings.ToLower(strings.TrimSpace(match[1 : len(match)-1]))
		entries, ok := lookup.Lookup(name)
		if !ok {
			return match
		}
		pool := buildPool(entries)
		if len(pool) == 0 {
			return match
		}
		picked := pool[rand.Intn(len(pool))]
		return "[" + resolveDeep(picked, lookup, depth-1) + "]"
	})
}

// resolveDeep recursively resolves sub-table placeholders without adding brackets,
// so that resolveEntry's single bracket layer is the only one in the output.
func resolveDeep(entry string, lookup OracleLookup, depth int) string {
	if depth == 0 || lookup == nil {
		return entry
	}
	return placeholderRegex.ReplaceAllStringFunc(entry, func(match string) string {
		name := strings.ToLower(strings.TrimSpace(match[1 : len(match)-1]))
		entries, ok := lookup.Lookup(name)
		if !ok {
			return match
		}
		pool := buildPool(entries)
		if len(pool) == 0 {
			return match
		}
		picked := pool[rand.Intn(len(pool))]
		return resolveDeep(picked, lookup, depth-1)
	})
}

// parseOracle detects an @name token and returns a RollResult picked from the
// matching oracle. User-defined oracles are checked first, then builtins.
// Returns nil if the token is not an @name reference.
func parseOracle(token string, lookup OracleLookup) *RollResult {
	if !strings.HasPrefix(token, "@") {
		return nil
	}
	name := strings.ToLower(strings.TrimSpace(token[1:]))

	if lookup != nil {
		if entries, ok := lookup.Lookup(name); ok {
			pool := buildPool(entries)
			if len(pool) > 0 {
				picked := pool[rand.Intn(len(pool))]
				return &RollResult{Notation: token, Picked: resolveEntry(picked, lookup, 5)}
			}
		}
	}

	return &RollResult{Notation: token, Err: fmt.Errorf("unknown oracle: %s", name)}
}
