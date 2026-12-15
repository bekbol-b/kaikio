// Package content checks the texts masters write: the blocks of a service
// description or of the master's "about", and their translations (#12, #13).
// Pure functions, shared by the catalog and account areas.
package content

import (
	"strings"

	"kaikio/internal/i18n"
	"kaikio/internal/models"
)

// Text blocks of a service description and of the master's "about", in the
// order the pages show them (#13).
var (
	ServiceBlocks = []string{"includes", "for_whom", "lasts", "prepare", "aftercare"}
	AboutBlocks   = []string{"experience", "education", "materials"}
)

const (
	MaxBlockText   = 500
	MaxBioText     = 1000
	MaxServiceName = 100
)

// CleanBlocks trims the texts and drops empty ones. It refuses unknown keys
// and texts over MaxBlockText characters.
func CleanBlocks(in map[string]string, allowed []string) (map[string]string, bool) {
	out := map[string]string{}
	for k, v := range in {
		known := false
		for _, a := range allowed {
			known = known || a == k
		}
		v = strings.TrimSpace(v)
		if !known || len([]rune(v)) > MaxBlockText {
			return nil, false
		}
		if v != "" {
			out[k] = v
		}
	}
	return out, true
}

// CleanMasterTexts checks the translations of a master's texts (#12): known
// languages only, the same limits as the main texts. Empty ones are dropped.
func CleanMasterTexts(in map[string]models.MasterText) (map[string]models.MasterText, bool) {
	out := map[string]models.MasterText{}
	for lang, t := range in {
		about, ok := CleanBlocks(t.About, AboutBlocks)
		t = models.MasterText{Bio: strings.TrimSpace(t.Bio), About: about}
		if !i18n.IsSupported(lang) || !ok || len([]rune(t.Bio)) > MaxBioText {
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

// CleanServiceTexts is CleanMasterTexts for a service.
func CleanServiceTexts(in map[string]models.ServiceText) (map[string]models.ServiceText, bool) {
	out := map[string]models.ServiceText{}
	for lang, t := range in {
		details, ok := CleanBlocks(t.Details, ServiceBlocks)
		t = models.ServiceText{Name: strings.TrimSpace(t.Name), Description: strings.TrimSpace(t.Description), Details: details}
		if !i18n.IsSupported(lang) || !ok || len([]rune(t.Name)) > MaxServiceName || len([]rune(t.Description)) > MaxBlockText {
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
