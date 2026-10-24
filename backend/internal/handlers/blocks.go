package handlers

import "strings"

// Text blocks of a service description and of the master's "about", in the
// order the pages show them (#13).
var (
	serviceBlocks = []string{"includes", "for_whom", "lasts", "prepare", "aftercare"}
	aboutBlocks   = []string{"experience", "education", "materials"}
)

const maxBlockText = 500

// cleanBlocks trims the texts and drops empty ones. It refuses unknown keys
// and texts over maxBlockText characters.
func cleanBlocks(in map[string]string, allowed []string) (map[string]string, bool) {
	out := map[string]string{}
	for k, v := range in {
		known := false
		for _, a := range allowed {
			known = known || a == k
		}
		v = strings.TrimSpace(v)
		if !known || len([]rune(v)) > maxBlockText {
			return nil, false
		}
		if v != "" {
			out[k] = v
		}
	}
	return out, true
}

// jsonOrNull is SQL NULL for a nil map (the request didn't send the field),
// so COALESCE keeps what is stored; pgx would send a nil map as JSON null.
func jsonOrNull(m map[string]string) any {
	if m == nil {
		return nil
	}
	return m
}
