package catalog

import (
	"errors"
	"testing"

	"kaikio/internal/models"
)

func TestClean(t *testing.T) {
	ok := Input{Name: "  Маникюр ", Description: " Гель-лак ", Price: 800, DurationMin: 60,
		Details: map[string]string{"lasts": " 3 недели ", "prepare": ""}}
	if err := ok.Clean(); err != nil {
		t.Fatal(err)
	}
	if ok.Name != "Маникюр" || ok.Description != "Гель-лак" || len(ok.Details) != 1 || ok.Details["lasts"] != "3 недели" {
		t.Fatalf("cleaned = %+v", ok)
	}
	for _, tc := range []struct {
		in   Input
		want error
	}{
		{Input{Name: " ", Price: 800, DurationMin: 60}, ErrNameRequired},
		{Input{Name: "a", Price: -1, DurationMin: 60}, ErrPriceInvalid},
		{Input{Name: "a", Price: MaxPrice + 1, DurationMin: 60}, ErrPriceInvalid},
		{Input{Name: "a", Price: 0, DurationMin: MinDurationMin - 1}, ErrDurationInvalid},
		{Input{Name: "a", Price: 0, DurationMin: MaxDurationMin + 1}, ErrDurationInvalid},
		{Input{Name: "a", DurationMin: 60, Details: map[string]string{"price": "1"}}, ErrDetailsInvalid},
		{Input{Name: "a", DurationMin: 60, Translations: map[string]models.ServiceText{"de": {Name: "x"}}}, ErrTranslationInvalid},
	} {
		if err := tc.in.Clean(); !errors.Is(err, tc.want) {
			t.Errorf("Clean(%+v) = %v, want %v", tc.in, err, tc.want)
		}
	}
	free := Input{Name: "Консультация", Price: 0, DurationMin: MaxDurationMin}
	if err := free.Clean(); err != nil {
		t.Errorf("free service: %v", err)
	}
}
