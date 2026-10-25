package content

import (
	"strings"
	"testing"

	"kaikio/internal/models"
)

func TestCleanBlocks(t *testing.T) {
	got, ok := CleanBlocks(map[string]string{"includes": "  Снятие, форма  ", "lasts": " "}, ServiceBlocks)
	if !ok || len(got) != 1 || got["includes"] != "Снятие, форма" {
		t.Fatalf("got %v, %v", got, ok)
	}
	if _, ok := CleanBlocks(map[string]string{"price": "x"}, ServiceBlocks); ok {
		t.Fatal("unknown key accepted")
	}
	if _, ok := CleanBlocks(map[string]string{"experience": strings.Repeat("я", MaxBlockText+1)}, AboutBlocks); ok {
		t.Fatal("long text accepted")
	}
}

func TestCleanTexts(t *testing.T) {
	got, ok := CleanServiceTexts(map[string]models.ServiceText{
		"en": {Name: " Manicure ", Details: map[string]string{"lasts": "3–4 weeks", "prepare": " "}},
		"ky": {Name: " ", Details: map[string]string{"prepare": ""}},
	})
	if !ok || len(got) != 1 || got["en"].Name != "Manicure" || len(got["en"].Details) != 1 {
		t.Fatalf("got %+v, %v", got, ok)
	}
	for _, in := range []map[string]models.ServiceText{
		{"de": {Name: "Maniküre"}},
		{"en": {Name: strings.Repeat("a", MaxServiceName+1)}},
		{"en": {Details: map[string]string{"price": "1"}}},
	} {
		if _, ok := CleanServiceTexts(in); ok {
			t.Errorf("accepted %+v", in)
		}
	}
	if _, ok := CleanMasterTexts(map[string]models.MasterText{"ru": {Bio: strings.Repeat("я", MaxBioText+1)}}); ok {
		t.Error("long bio accepted")
	}
	if got, ok := CleanMasterTexts(map[string]models.MasterText{"ky": {About: map[string]string{"experience": "6 жыл"}}}); !ok || got["ky"].About["experience"] != "6 жыл" {
		t.Errorf("got %+v, %v", got, ok)
	}
}
