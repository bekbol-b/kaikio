package client

import (
	"context"
	"errors"
	"strings"
	"testing"

	"kaikio/internal/models"
)

type fakeRepo struct {
	notes map[string]string
}

func (f *fakeRepo) List(context.Context, int64) ([]Client, error) { return nil, nil }

func (f *fakeRepo) Get(context.Context, int64, string) (*Client, []models.Booking, error) {
	return nil, nil, ErrNotFound
}

func (f *fakeRepo) SetNote(_ context.Context, _ int64, phone, note string) error {
	if _, ok := f.notes[phone]; !ok {
		return ErrNotFound
	}
	f.notes[phone] = note
	return nil
}

func TestSetNote(t *testing.T) {
	repo := &fakeRepo{notes: map[string]string{"+996700000001": ""}}
	s := &Service{Repo: repo}
	ctx := context.Background()
	for _, tc := range []struct {
		phone, note, want string
		err               error
	}{
		{"+996700000001", "  likes short nails \n", "likes short nails", nil},
		{"+996700000001", strings.Repeat("я", MaxNote), strings.Repeat("я", MaxNote), nil},
		{"+996700000001", strings.Repeat("я", MaxNote+1), "", ErrNoteTooLong},
		{"+996700000002", "note", "", ErrNotFound},
	} {
		got, err := s.SetNote(ctx, 1, tc.phone, tc.note)
		if !errors.Is(err, tc.err) || got != tc.want {
			t.Errorf("SetNote(%q, %d chars) = %q, %v; want %q, %v", tc.phone, len([]rune(tc.note)), got, err, tc.want, tc.err)
		}
	}
	if repo.notes["+996700000001"] != strings.Repeat("я", MaxNote) {
		t.Error("the too long note was saved")
	}
}
