package handlers

import "testing"

func TestNormalizePhone(t *testing.T) {
	cases := []struct {
		in, want string
		ok       bool
	}{
		{"+996 555 12-34-56", "+996555123456", true},
		{"555123456", "+996555123456", true},
		{"0555 123 456", "+996555123456", true},
		{"996555123456", "+996555123456", true},
		{"+7 701 123 45 67", "+77011234567", true},
		{"12345", "12345", false},
		{"+996 555 12 34 5", "+99655512345", false},
		{"+996 555 12 34 567", "+9965551234567", false},
	}
	for _, c := range cases {
		got, ok := normalizePhone(c.in)
		if got != c.want || ok != c.ok {
			t.Errorf("normalizePhone(%q) = %q, %v; want %q, %v", c.in, got, ok, c.want, c.ok)
		}
	}
}

func TestNormalizeInstagram(t *testing.T) {
	cases := []struct {
		in, want string
		ok       bool
	}{
		{"", "", true},
		{"@aigerim.brows", "aigerim.brows", true},
		{"https://www.instagram.com/aigerim_brows/?igsh=abc", "aigerim_brows", true},
		{"instagram.com/aigerim", "aigerim", true},
		{"not a name", "not a name", false},
	}
	for _, c := range cases {
		got, ok := normalizeInstagram(c.in)
		if got != c.want || ok != c.ok {
			t.Errorf("normalizeInstagram(%q) = %q, %v; want %q, %v", c.in, got, ok, c.want, c.ok)
		}
	}
}
