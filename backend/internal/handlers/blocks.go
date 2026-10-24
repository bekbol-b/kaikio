package handlers

import (
	"strings"

	"kaikio/internal/i18n"
	"kaikio/internal/models"
)

// Text blocks of a service description and of the master's "about", in the
// order the pages show them (#13).
var (
	serviceBlocks = []string{"includes", "for_whom", "lasts", "prepare", "aftercare"}
	aboutBlocks   = []string{"experience", "education", "materials"}
)

const (
	maxBlockText   = 500
	maxBioText     = 1000
	maxServiceName = 100
)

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
func jsonOrNull[M ~map[string]V, V any](m M) any {
	if m == nil {
		return nil
	}
	return m
}

// cleanMasterTexts checks the translations of a master's texts (#12): known
// languages only, the same limits as the main texts. Empty ones are dropped.
func cleanMasterTexts(in map[string]models.MasterText) (map[string]models.MasterText, bool) {
	out := map[string]models.MasterText{}
	for lang, t := range in {
		about, ok := cleanBlocks(t.About, aboutBlocks)
		t = models.MasterText{Bio: strings.TrimSpace(t.Bio), About: about}
		if !i18n.IsSupported(lang) || !ok || len([]rune(t.Bio)) > maxBioText {
			return nil, false
		}
		if len(t.About) == 0 {
			t.About = nil
		}
		if t.Bio != "" || t.About != nil {
			out[lang] = t
		}
	}
	return out, true
}

// cleanServiceTexts is cleanMasterTexts for a service.
func cleanServiceTexts(in map[string]models.ServiceText) (map[string]models.ServiceText, bool) {
	out := map[string]models.ServiceText{}
	for lang, t := range in {
		details, ok := cleanBlocks(t.Details, serviceBlocks)
		t = models.ServiceText{Name: strings.TrimSpace(t.Name), Description: strings.TrimSpace(t.Description), Details: details}
		if !i18n.IsSupported(lang) || !ok || len([]rune(t.Name)) > maxServiceName || len([]rune(t.Description)) > maxBlockText {
			return nil, false
		}
		if len(t.Details) == 0 {
			t.Details = nil
		}
		if t.Name != "" || t.Description != "" || t.Details != nil {
			out[lang] = t
		}
	}
	return out, true
}
